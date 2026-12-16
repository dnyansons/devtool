package handlers

import (
	"database/sql"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"salon/internal/auth"
	"salon/internal/db"
	"salon/internal/httputil"
	"salon/internal/models"
)

const maxLogoBytes = 1572864 // 1.5 MB raw image cap

var allowedLogoMimes = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
	"image/webp": true,
	"image/gif":  true,
}

type ProfileHandler struct {
	DB *sql.DB
}

type updateProfileReq struct {
	UserName        string  `json:"user_name"`
	UserEmail       string  `json:"user_email"`
	CurrentPassword string  `json:"current_password"`
	NewPassword     string  `json:"new_password"`
	SalonName       string  `json:"salon_name"`
	OwnerName       string  `json:"owner_name"`
	Phone           string  `json:"phone"`
	Email           string  `json:"email"`
	Address         string  `json:"address"`
	City            string  `json:"city"`
	State           string  `json:"state"`
	Pincode         string  `json:"pincode"`
	Tagline         string  `json:"tagline"`
	GSTNumber       string  `json:"gst_number"`
	OpeningHours    string  `json:"opening_hours"`
	Website         string  `json:"website"`
	Instagram       string  `json:"instagram"`
	About           string  `json:"about"`
	UPIID           string  `json:"upi_id"`
	LogoURL         *string `json:"logo_url"`
}

type logoURLReq struct {
	LogoURL string `json:"logo_url"`
}

func (h *ProfileHandler) Get(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"salon":        ac.Salon,
		"user":         ac.User,
		"subscription": ac.Subscription,
	})
}

func (h *ProfileHandler) Update(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var req updateProfileReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}

	salonName := strings.TrimSpace(req.SalonName)
	ownerName := strings.TrimSpace(req.OwnerName)
	userName := strings.TrimSpace(req.UserName)
	if userName == "" {
		userName = ownerName
	}
	if ownerName == "" {
		ownerName = userName
	}
	phone := strings.TrimSpace(req.Phone)
	salonEmail := strings.ToLower(strings.TrimSpace(req.Email))
	userEmail := strings.ToLower(strings.TrimSpace(req.UserEmail))
	if userEmail == "" {
		userEmail = salonEmail
	}
	if salonEmail == "" {
		salonEmail = userEmail
	}

	if salonName == "" || ownerName == "" || phone == "" || salonEmail == "" || userEmail == "" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Salon name, owner name, phone, and email are required")
		return
	}
	upiID := strings.ToLower(strings.TrimSpace(req.UPIID))
	if upiID != "" && !strings.Contains(upiID, "@") {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "UPI ID must look like yourname@bank (e.g. salon@okaxis)")
		return
	}

	logoVal := ac.Salon.LogoURL
	if req.LogoURL != nil {
		cleaned, err := validateLogoURL(*req.LogoURL)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "INVALID_LOGO", err.Error())
			return
		}
		logoVal = cleaned
	}

	var newPassHash string
	if req.NewPassword != "" {
		if len(req.NewPassword) < 6 {
			httputil.WriteError(w, http.StatusBadRequest, "WEAK_PASSWORD", "New password must be at least 6 characters")
			return
		}
		var currentHash string
		if err := h.DB.QueryRow(`SELECT password_hash FROM users WHERE id = ? AND salon_id = ?`, ac.User.ID, ac.Salon.ID).Scan(&currentHash); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not verify user credentials")
			return
		}
		if !auth.CheckPassword(currentHash, req.CurrentPassword) {
			httputil.WriteError(w, http.StatusBadRequest, "WRONG_PASSWORD", "Current password is incorrect")
			return
		}
		hVal, err := auth.HashPassword(req.NewPassword)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "SERVER_ERROR", "Could not secure new password")
			return
		}
		newPassHash = hVal
	}

	// Ensure user email doesn't conflict with another user inside the same salon.
	var dup int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM users WHERE salon_id = ? AND LOWER(email) = LOWER(?) AND id != ?`, ac.Salon.ID, userEmail, ac.User.ID).Scan(&dup)
	if dup > 0 {
		httputil.WriteError(w, http.StatusConflict, "EMAIL_EXISTS", "Another login in this salon already uses that email")
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not start profile update")
		return
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.Exec(`
		UPDATE salons
		SET name = ?, owner_name = ?, phone = ?, email = ?, address = ?, city = ?,
		    state = ?, pincode = ?, tagline = ?, gst_number = ?, opening_hours = ?,
		    website = ?, instagram = ?, about = ?, logo_url = ?, upi_id = ?
		WHERE id = ?`,
		salonName, ownerName, phone, salonEmail,
		strings.TrimSpace(req.Address), strings.TrimSpace(req.City),
		strings.TrimSpace(req.State), strings.TrimSpace(req.Pincode),
		strings.TrimSpace(req.Tagline), strings.ToUpper(strings.TrimSpace(req.GSTNumber)),
		strings.TrimSpace(req.OpeningHours), strings.TrimSpace(req.Website),
		strings.TrimSpace(req.Instagram), strings.TrimSpace(req.About),
		logoVal, upiID, ac.Salon.ID,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not save salon profile")
		return
	}

	if newPassHash != "" {
		_, err = tx.Exec(`UPDATE users SET name = ?, email = ?, password_hash = ? WHERE id = ? AND salon_id = ?`,
			userName, userEmail, newPassHash, ac.User.ID, ac.Salon.ID)
	} else {
		_, err = tx.Exec(`UPDATE users SET name = ?, email = ? WHERE id = ? AND salon_id = ?`,
			userName, userEmail, ac.User.ID, ac.Salon.ID)
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not save user profile")
		return
	}

	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not commit profile update")
		return
	}

	updatedSalon, _ := db.GetSalonByID(h.DB, ac.Salon.ID)
	updatedUser := models.User{
		ID:        ac.User.ID,
		SalonID:   ac.Salon.ID,
		Name:      userName,
		Email:     userEmail,
		Role:      ac.User.Role,
		IsActive:  ac.User.IsActive,
		CreatedAt: ac.User.CreatedAt,
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Profile and salon details updated",
		"salon":   updatedSalon,
		"user":    updatedUser,
	})
}

func (h *ProfileHandler) UploadLogo(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var logoURL string
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.HasPrefix(ct, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, maxLogoBytes+64*1024)
		if err := r.ParseMultipartForm(maxLogoBytes + 64*1024); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "FILE_TOO_LARGE", "Logo file must be under 1.5 MB")
			return
		}
		file, _, err := r.FormFile("logo")
		if err != nil {
			file, _, err = r.FormFile("file")
			if err != nil {
				httputil.WriteError(w, http.StatusBadRequest, "MISSING_FILE", "Upload an image under form field 'logo'")
				return
			}
		}
		defer file.Close()
		rawBytes, err := io.ReadAll(io.LimitReader(file, maxLogoBytes+1))
		if err != nil || len(rawBytes) == 0 {
			httputil.WriteError(w, http.StatusBadRequest, "INVALID_FILE", "Could not read logo image")
			return
		}
		if len(rawBytes) > maxLogoBytes {
			httputil.WriteError(w, http.StatusBadRequest, "FILE_TOO_LARGE", "Logo image must be 1.5 MB or smaller")
			return
		}
		mime := http.DetectContentType(rawBytes)
		if !allowedLogoMimes[mime] {
			httputil.WriteError(w, http.StatusBadRequest, "INVALID_MIME", "Logo must be PNG, JPEG, WebP, or GIF")
			return
		}
		logoURL = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(rawBytes)
	} else {
		var req logoURLReq
		if err := httputil.DecodeJSON(r, &req); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
			return
		}
		cleaned, err := validateLogoURL(req.LogoURL)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "INVALID_LOGO", err.Error())
			return
		}
		logoURL = cleaned
	}

	if _, err := h.DB.Exec(`UPDATE salons SET logo_url = ? WHERE id = ?`, logoURL, ac.Salon.ID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not save salon logo")
		return
	}
	updatedSalon, _ := db.GetSalonByID(h.DB, ac.Salon.ID)
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Salon logo updated",
		"salon":   updatedSalon,
	})
}

func (h *ProfileHandler) DeleteLogo(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	if _, err := h.DB.Exec(`UPDATE salons SET logo_url = '' WHERE id = ?`, ac.Salon.ID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not remove salon logo")
		return
	}
	updatedSalon, _ := db.GetSalonByID(h.DB, ac.Salon.ID)
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Salon logo removed",
		"salon":   updatedSalon,
	})
}

func validateLogoURL(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "", nil
	}
	if strings.HasPrefix(v, "data:") {
		comma := strings.IndexByte(v, ',')
		if comma <= 5 {
			return "", errors.New("malformed data URI")
		}
		meta := strings.ToLower(v[:comma])
		if !strings.HasSuffix(meta, ";base64") {
			return "", errors.New("logo data URI must be base64 encoded")
		}
		mime := strings.TrimPrefix(strings.TrimSuffix(meta, ";base64"), "data:")
		if !allowedLogoMimes[mime] {
			return "", errors.New("logo image must be PNG, JPEG, WebP, or GIF")
		}
		decoded, err := base64.StdEncoding.DecodeString(v[comma+1:])
		if err != nil {
			return "", errors.New("invalid base64 logo image")
		}
		if len(decoded) > maxLogoBytes {
			return "", errors.New("logo image must be 1.5 MB or smaller")
		}
		return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(decoded), nil
	}
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return "", errors.New("logo URL must be an uploaded PNG/JPG/WebP/GIF image or valid http(s) URL")
	}
	if len(v) > 2048 {
		return "", errors.New("logo URL is too long")
	}
	return v, nil
}
