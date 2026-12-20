package handlers

import (
	"net/http"
	"strings"
	"time"

	"database/sql"

	"kreport/internal/auth"
	"kreport/internal/db"
	"kreport/internal/httputil"
	"kreport/internal/models"
)

type ProfileHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type updateProfileReq struct {
	Name          string `json:"name"`
	Tagline       string `json:"tagline"`
	OwnerName     string `json:"owner_name"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	Address       string `json:"address"`
	City          string `json:"city"`
	State         string `json:"state"`
	Pincode       string `json:"pincode"`
	GSTNumber     string `json:"gst_number"`
	UPIID         string `json:"upi_id"`
	ReceiptFooter string `json:"receipt_footer"`
}

func (h *ProfileHandler) Get(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	profile, err := db.GetCenterProfile(h.DB)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load center profile")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"center": profile})
}

func (h *ProfileHandler) Update(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req updateProfileReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Center name is required")
		return
	}

	ts := db.FormatTime(h.Now())
	_, err := h.DB.Exec(`
		UPDATE center_profile
		SET name = ?, tagline = ?, owner_name = ?, phone = ?, email = ?,
			address = ?, city = ?, state = ?, pincode = ?, gst_number = ?,
			upi_id = ?, receipt_footer = ?, updated_at = ?
		WHERE id = 1`,
		name,
		strings.TrimSpace(req.Tagline),
		strings.TrimSpace(req.OwnerName),
		strings.TrimSpace(req.Phone),
		strings.TrimSpace(req.Email),
		strings.TrimSpace(req.Address),
		strings.TrimSpace(req.City),
		strings.TrimSpace(req.State),
		strings.TrimSpace(req.Pincode),
		strings.ToUpper(strings.TrimSpace(req.GSTNumber)),
		strings.TrimSpace(req.UPIID),
		strings.TrimSpace(req.ReceiptFooter),
		ts,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update center profile")
		return
	}
	profile := models.CenterProfile{
		ID:            1,
		Name:          name,
		Tagline:       strings.TrimSpace(req.Tagline),
		OwnerName:     strings.TrimSpace(req.OwnerName),
		Phone:         strings.TrimSpace(req.Phone),
		Email:         strings.TrimSpace(req.Email),
		Address:       strings.TrimSpace(req.Address),
		City:          strings.TrimSpace(req.City),
		State:         strings.TrimSpace(req.State),
		Pincode:       strings.TrimSpace(req.Pincode),
		GSTNumber:     strings.ToUpper(strings.TrimSpace(req.GSTNumber)),
		UPIID:         strings.TrimSpace(req.UPIID),
		ReceiptFooter: strings.TrimSpace(req.ReceiptFooter),
		UpdatedAt:     ts,
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"center": profile})
}
