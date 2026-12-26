package router

import (
	"database/sql"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"kreport/internal/auth"
	"kreport/internal/config"
	"kreport/internal/handlers"
	"kreport/internal/httputil"
)

type Deps struct {
	DB     *sql.DB
	Config config.Config
	Now    func() time.Time
}

func New(d Deps) http.Handler {
	if d.Now == nil {
		d.Now = time.Now
	}

	authH := &auth.Handler{DB: d.DB, JWTSecret: d.Config.JWTSecret, Now: d.Now}
	dashH := &handlers.DashboardHandler{DB: d.DB, Now: d.Now}
	profH := &handlers.ProfileHandler{DB: d.DB, Now: d.Now}
	clientH := &handlers.ClientsHandler{DB: d.DB, Now: d.Now}
	svcH := &handlers.ServicesHandler{DB: d.DB, Now: d.Now}
	entryH := &handlers.EntriesHandler{DB: d.DB, Now: d.Now}
	billH := &handlers.BillsHandler{DB: d.DB, Now: d.Now}
	repH := &handlers.ReportsHandler{DB: d.DB, Now: d.Now}
	fbH := &handlers.FeedbackHandler{DB: d.DB, Now: d.Now}

	requireAuth := auth.RequireAuth(d.DB, d.Config.JWTSecret, d.Now)

	apiMux := http.NewServeMux()

	// Public endpoints
	apiMux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "kreport"})
	})
	apiMux.HandleFunc("/api/auth/login", methodOnly(http.MethodPost, authH.Login))
	apiMux.HandleFunc("/api/auth/register", methodOnly(http.MethodPost, authH.Register))

	apiMux.HandleFunc("/api/public/feedback/", func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.URL.Path, "/api/public/feedback/")
		token = strings.Trim(token, "/")
		switch r.Method {
		case http.MethodGet:
			fbH.PublicGet(w, r, token)
		case http.MethodPost:
			fbH.PublicSubmit(w, r, token)
		default:
			methodNotAllowed(w)
		}
	})

	// Authenticated session & center profile
	apiMux.Handle("/api/auth/me", requireAuth(http.HandlerFunc(methodOnly(http.MethodGet, authH.Me))))
	apiMux.Handle("/api/dashboard", requireAuth(http.HandlerFunc(methodOnly(http.MethodGet, dashH.Summary))))
	apiMux.Handle("/api/users", requireAuth(http.HandlerFunc(methodOnly(http.MethodGet, authH.ListUsers))))
	apiMux.Handle("/api/users/", requireAuth(idDispatch("/api/users/", func(w http.ResponseWriter, r *http.Request, id int64) {
		if r.Method != http.MethodPatch {
			methodNotAllowed(w)
			return
		}
		authH.UpdateUser(w, r, id)
	})))

	apiMux.Handle("/api/profile", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			profH.Get(w, r)
		case http.MethodPut:
			profH.Update(w, r)
		default:
			methodNotAllowed(w)
		}
	})))

	// Clients
	apiMux.Handle("/api/clients", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			clientH.List(w, r)
		case http.MethodPost:
			clientH.Create(w, r)
		default:
			methodNotAllowed(w)
		}
	})))
	apiMux.Handle("/api/clients/", requireAuth(idDispatch("/api/clients/", func(w http.ResponseWriter, r *http.Request, id int64) {
		switch r.Method {
		case http.MethodGet:
			clientH.Detail(w, r, id)
		case http.MethodPut:
			clientH.Update(w, r, id)
		case http.MethodDelete:
			clientH.Delete(w, r, id)
		default:
			methodNotAllowed(w)
		}
	})))

	// Services
	apiMux.Handle("/api/services", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			svcH.List(w, r)
		case http.MethodPost:
			svcH.Create(w, r)
		default:
			methodNotAllowed(w)
		}
	})))
	apiMux.Handle("/api/services/", requireAuth(idDispatch("/api/services/", func(w http.ResponseWriter, r *http.Request, id int64) {
		switch r.Method {
		case http.MethodPut:
			svcH.Update(w, r, id)
		case http.MethodDelete:
			svcH.Delete(w, r, id)
		default:
			methodNotAllowed(w)
		}
	})))

	// Data Entries (Desk Workbench + Register)
	apiMux.Handle("/api/data-entries", requireAuth(http.HandlerFunc(methodOnly(http.MethodGet, entryH.List))))
	apiMux.Handle("/api/data-entries/batch", requireAuth(http.HandlerFunc(methodOnly(http.MethodPost, entryH.CreateBatch))))
	apiMux.Handle("/api/data-entries/", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/api/data-entries/")
		if strings.HasSuffix(rest, "/status") {
			id, err := httputil.ParseID(strings.TrimSuffix(rest, "/status"))
			if err != nil {
				httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "Invalid entry ID")
				return
			}
			if r.Method != http.MethodPatch {
				methodNotAllowed(w)
				return
			}
			entryH.UpdateStatus(w, r, id)
			return
		}
		id, err := httputil.ParseID(rest)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "Invalid entry ID")
			return
		}
		switch r.Method {
		case http.MethodPut:
			entryH.Update(w, r, id)
		case http.MethodDelete:
			entryH.Delete(w, r, id)
		default:
			methodNotAllowed(w)
		}
	})))

	// Billing & Download PDF Receipt
	apiMux.Handle("/api/bills", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			billH.List(w, r)
		case http.MethodPost:
			billH.Create(w, r)
		default:
			methodNotAllowed(w)
		}
	})))
	apiMux.Handle("/api/bills/", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/api/bills/")
		if strings.HasSuffix(rest, "/payment") {
			id, err := httputil.ParseID(strings.TrimSuffix(rest, "/payment"))
			if err != nil {
				httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "Invalid bill ID")
				return
			}
			if r.Method != http.MethodPatch {
				methodNotAllowed(w)
				return
			}
			billH.UpdatePayment(w, r, id)
			return
		}
		if strings.HasSuffix(rest, "/receipt.pdf") {
			id, err := httputil.ParseID(strings.TrimSuffix(rest, "/receipt.pdf"))
			if err != nil {
				httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "Invalid bill ID")
				return
			}
			if r.Method != http.MethodGet {
				methodNotAllowed(w)
				return
			}
			billH.DownloadPDFReceipt(w, r, id)
			return
		}
		id, err := httputil.ParseID(rest)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "Invalid bill ID")
			return
		}
		switch r.Method {
		case http.MethodGet:
			billH.Get(w, r, id)
		case http.MethodPut:
			billH.Update(w, r, id)
		default:
			methodNotAllowed(w)
		}
	})))

	// Reports
	apiMux.Handle("/api/reports/entries", requireAuth(http.HandlerFunc(methodOnly(http.MethodGet, repH.Entries))))
	apiMux.Handle("/api/reports/summary", requireAuth(http.HandlerFunc(methodOnly(http.MethodGet, repH.Summary))))

	// Feedback
	apiMux.Handle("/api/feedback", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			fbH.List(w, r)
		case http.MethodPost:
			fbH.Create(w, r)
		default:
			methodNotAllowed(w)
		}
	})))
	apiMux.Handle("/api/feedback/request-link", requireAuth(http.HandlerFunc(methodOnly(http.MethodPost, fbH.GenerateLink))))
	apiMux.Handle("/api/feedback/", requireAuth(idDispatch("/api/feedback/", func(w http.ResponseWriter, r *http.Request, id int64) {
		switch r.Method {
		case http.MethodPatch:
			fbH.Update(w, r, id)
		case http.MethodDelete:
			fbH.Delete(w, r, id)
		default:
			methodNotAllowed(w)
		}
	})))

	root := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			apiMux.ServeHTTP(w, r)
			return
		}
		serveSPA(d.Config.FrontendDir, w, r)
	})

	return withCORS(d.Config.AllowOrigin, root)
}

func methodOnly(method string, fn http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			methodNotAllowed(w)
			return
		}
		fn(w, r)
	}
}

func methodNotAllowed(w http.ResponseWriter) {
	httputil.WriteError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed")
}

func idDispatch(prefix string, fn func(http.ResponseWriter, *http.Request, int64)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimPrefix(r.URL.Path, prefix)
		id, err := httputil.ParseID(raw)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "Invalid numeric resource ID")
			return
		}
		fn(w, r, id)
	}
}

func withCORS(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func serveSPA(distDir string, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w)
		return
	}
	if distDir == "" {
		http.NotFound(w, r)
		return
	}
	indexPath := filepath.Join(distDir, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{
			"service": "KReport Subdomain API",
			"status":  "running",
		})
		return
	}
	cleanURLPath := path.Clean("/" + r.URL.Path)
	for _, seg := range strings.Split(strings.TrimPrefix(cleanURLPath, "/"), "/") {
		if strings.HasPrefix(seg, ".") {
			http.NotFound(w, r)
			return
		}
	}
	candidate := filepath.Join(distDir, filepath.FromSlash(strings.TrimPrefix(cleanURLPath, "/")))
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
		if strings.HasPrefix(cleanURLPath, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		http.ServeFile(w, r, candidate)
		return
	}
	if strings.HasPrefix(cleanURLPath, "/assets/") {
		http.NotFound(w, r)
		return
	}
	switch strings.ToLower(path.Ext(cleanURLPath)) {
	case ".js", ".mjs", ".css", ".map", ".svg", ".png", ".jpg", ".jpeg", ".webp", ".ico", ".woff", ".woff2":
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, indexPath)
}
