package router

import (
	"database/sql"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"salon/internal/auth"
	"salon/internal/config"
	"salon/internal/handlers"
	"salon/internal/httputil"
	"salon/internal/subscription"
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
	adminH := &handlers.AdminHandler{DB: d.DB, Config: d.Config, Now: d.Now}
	profH := &handlers.ProfileHandler{DB: d.DB}
	subH := &handlers.SubscriptionHandler{DB: d.DB, Now: d.Now}
	dashH := &handlers.DashboardHandler{DB: d.DB, Now: d.Now}
	custH := &handlers.CustomersHandler{DB: d.DB, Now: d.Now}
	svcH := &handlers.ServicesHandler{DB: d.DB, Now: d.Now}
	staffH := &handlers.StaffHandler{DB: d.DB, Now: d.Now}
	apptH := &handlers.AppointmentsHandler{DB: d.DB, Now: d.Now}
	invH := &handlers.InvoicesHandler{DB: d.DB, Now: d.Now}
	repH := &handlers.ReportsHandler{DB: d.DB, Now: d.Now}

	requireAuth := auth.RequireAuth(d.DB, d.Config.JWTSecret, d.Now)
	requireAdmin := auth.RequirePlatformAdmin(d.Config.JWTSecret, d.Now)
	requireSub := auth.RequireActiveSubscription
	requireBilling := auth.RequireModule(subscription.ModuleBilling)
	requireReports := auth.RequireModule(subscription.ModuleReports)
	requireStaff := auth.RequireModule(subscription.ModuleStaff)

	apiMux := http.NewServeMux()

	// Public endpoints
	apiMux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	apiMux.HandleFunc("/api/public/plans", methodOnly(http.MethodGet, authH.PublicPlans))
	apiMux.HandleFunc("/api/public/salon/", methodOnly(http.MethodGet, authH.PublicSalonLookup))
	apiMux.HandleFunc("/api/auth/register", methodOnly(http.MethodPost, authH.Register))
	apiMux.HandleFunc("/api/auth/login", methodOnly(http.MethodPost, authH.Login))

	// DnyansonsDesk Platform Admin Panel endpoints
	apiMux.HandleFunc("/api/admin/login", methodOnly(http.MethodPost, adminH.Login))
	apiMux.Handle("/api/admin/me", requireAdmin(http.HandlerFunc(methodOnly(http.MethodGet, adminH.Me))))
	apiMux.Handle("/api/admin/reports/payments", requireAdmin(http.HandlerFunc(methodOnly(http.MethodGet, adminH.PaymentReport))))
	apiMux.Handle("/api/admin/settings", requireAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			adminH.GetSettings(w, r)
		case http.MethodPut:
			adminH.UpdateSettings(w, r)
		default:
			methodNotAllowed(w)
		}
	})))
	apiMux.Handle("/api/admin/subscription-requests", requireAdmin(http.HandlerFunc(methodOnly(http.MethodGet, adminH.ListSubscriptionRequests))))
	apiMux.Handle("/api/admin/subscription-requests/", requireAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/api/admin/subscription-requests/")
		if !strings.HasSuffix(rest, "/review") {
			httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Unknown subscription request route")
			return
		}
		idStr := strings.TrimSuffix(rest, "/review")
		id, err := httputil.ParseID(idStr)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "Invalid request ID")
			return
		}
		if r.Method != http.MethodPost {
			methodNotAllowed(w)
			return
		}
		adminH.ReviewSubscriptionRequest(w, r, id)
	})))
	apiMux.Handle("/api/admin/salons", requireAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			adminH.ListSalons(w, r)
		case http.MethodPost:
			adminH.CreateSalon(w, r)
		default:
			methodNotAllowed(w)
		}
	})))
	apiMux.Handle("/api/admin/salons/", requireAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/api/admin/salons/")
		if strings.HasSuffix(rest, "/subscription") {
			idStr := strings.TrimSuffix(rest, "/subscription")
			id, err := httputil.ParseID(idStr)
			if err != nil {
				httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "Invalid salon ID")
				return
			}
			if r.Method != http.MethodPatch {
				methodNotAllowed(w)
				return
			}
			adminH.UpdateSubscription(w, r, id)
			return
		}
		id, err := httputil.ParseID(rest)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "Invalid salon ID")
			return
		}
		switch r.Method {
		case http.MethodGet:
			adminH.GetSalon(w, r, id)
		case http.MethodPatch:
			adminH.UpdateSalon(w, r, id)
		case http.MethodDelete:
			adminH.DeleteSalon(w, r, id)
		default:
			methodNotAllowed(w)
		}
	})))

	// Authenticated (allowed even when trial expired so salon can manage profile & subscribe)
	apiMux.Handle("/api/auth/me", requireAuth(http.HandlerFunc(methodOnly(http.MethodGet, authH.Me))))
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
	apiMux.Handle("/api/profile/logo", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut:
			profH.UploadLogo(w, r)
		case http.MethodDelete:
			profH.DeleteLogo(w, r)
		default:
			methodNotAllowed(w)
		}
	})))
	apiMux.Handle("/api/subscription", requireAuth(http.HandlerFunc(methodOnly(http.MethodGet, subH.Get))))
	apiMux.Handle("/api/subscription/requests", requireAuth(http.HandlerFunc(methodOnly(http.MethodPost, subH.CreateRequest))))
	apiMux.Handle("/api/subscription/activate", requireAuth(http.HandlerFunc(methodOnly(http.MethodPost, subH.Activate))))

	// Core active-subscription modules (Basic, Standard, Premium)
	apiMux.Handle("/api/dashboard", requireAuth(requireSub(http.HandlerFunc(methodOnly(http.MethodGet, dashH.Summary)))))

	apiMux.Handle("/api/service-categories", requireAuth(requireSub(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			svcH.ListCategories(w, r)
		case http.MethodPost:
			svcH.CreateCategory(w, r)
		default:
			methodNotAllowed(w)
		}
	}))))
	apiMux.Handle("/api/service-categories/", requireAuth(requireSub(idDispatch("/api/service-categories/", func(w http.ResponseWriter, r *http.Request, id int64) {
		switch r.Method {
		case http.MethodPut:
			svcH.UpdateCategory(w, r, id)
		case http.MethodDelete:
			svcH.DeleteCategory(w, r, id)
		default:
			methodNotAllowed(w)
		}
	}))))

	apiMux.Handle("/api/services", requireAuth(requireSub(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			svcH.List(w, r)
		case http.MethodPost:
			svcH.Create(w, r)
		default:
			methodNotAllowed(w)
		}
	}))))
	apiMux.Handle("/api/services/", requireAuth(requireSub(idDispatch("/api/services/", func(w http.ResponseWriter, r *http.Request, id int64) {
		switch r.Method {
		case http.MethodPut:
			svcH.Update(w, r, id)
		case http.MethodDelete:
			svcH.Delete(w, r, id)
		default:
			methodNotAllowed(w)
		}
	}))))

	apiMux.Handle("/api/customers", requireAuth(requireSub(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			custH.List(w, r)
		case http.MethodPost:
			custH.Create(w, r)
		default:
			methodNotAllowed(w)
		}
	}))))
	apiMux.Handle("/api/customers/", requireAuth(requireSub(idDispatch("/api/customers/", func(w http.ResponseWriter, r *http.Request, id int64) {
		switch r.Method {
		case http.MethodGet:
			custH.Detail(w, r, id)
		case http.MethodPut:
			custH.Update(w, r, id)
		default:
			methodNotAllowed(w)
		}
	}))))

	apiMux.Handle("/api/appointments", requireAuth(requireSub(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			apptH.List(w, r)
		case http.MethodPost:
			apptH.Create(w, r)
		default:
			methodNotAllowed(w)
		}
	}))))
	apiMux.Handle("/api/appointments/", requireAuth(requireSub(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/api/appointments/")
		if strings.HasSuffix(rest, "/status") {
			idStr := strings.TrimSuffix(rest, "/status")
			id, err := httputil.ParseID(idStr)
			if err != nil {
				httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "Invalid appointment ID")
				return
			}
			if r.Method != http.MethodPatch {
				methodNotAllowed(w)
				return
			}
			apptH.UpdateStatus(w, r, id)
			return
		}
		id, err := httputil.ParseID(rest)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "Invalid appointment ID")
			return
		}
		switch r.Method {
		case http.MethodPut:
			apptH.Update(w, r, id)
		case http.MethodDelete:
			apptH.Delete(w, r, id)
		default:
			methodNotAllowed(w)
		}
	}))))

	// Standard + Premium modules: Billing & Reports
	apiMux.Handle("/api/invoices", requireAuth(requireBilling(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			invH.List(w, r)
		case http.MethodPost:
			invH.Create(w, r)
		default:
			methodNotAllowed(w)
		}
	}))))
	apiMux.Handle("/api/invoices/", requireAuth(requireBilling(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/api/invoices/")
		if strings.HasSuffix(rest, "/payment") {
			idStr := strings.TrimSuffix(rest, "/payment")
			id, err := httputil.ParseID(idStr)
			if err != nil {
				httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "Invalid invoice ID")
				return
			}
			if r.Method != http.MethodPatch {
				methodNotAllowed(w)
				return
			}
			invH.UpdatePayment(w, r, id)
			return
		}
		id, err := httputil.ParseID(rest)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "Invalid invoice ID")
			return
		}
		if r.Method != http.MethodGet {
			methodNotAllowed(w)
			return
		}
		invH.Get(w, r, id)
	}))))

	apiMux.Handle("/api/reports/daily", requireAuth(requireReports(http.HandlerFunc(methodOnly(http.MethodGet, repH.Daily)))))
	apiMux.Handle("/api/reports/monthly", requireAuth(requireReports(http.HandlerFunc(methodOnly(http.MethodGet, repH.Monthly)))))

	// Premium only: Staff details & commissions
	apiMux.Handle("/api/staff", requireAuth(requireStaff(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			staffH.List(w, r)
		case http.MethodPost:
			staffH.Create(w, r)
		default:
			methodNotAllowed(w)
		}
	}))))
	apiMux.Handle("/api/staff/commissions", requireAuth(requireStaff(http.HandlerFunc(methodOnly(http.MethodGet, staffH.Commissions)))))
	apiMux.Handle("/api/staff/", requireAuth(requireStaff(idDispatch("/api/staff/", func(w http.ResponseWriter, r *http.Request, id int64) {
		if r.Method != http.MethodPut {
			methodNotAllowed(w)
			return
		}
		staffH.Update(w, r, id)
	}))))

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
			"service": "DnyansonsDesk Salon SaaS API",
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
