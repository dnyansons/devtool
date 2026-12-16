package httputil

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"
)

type ErrorBody struct {
	Code         string `json:"code"`
	Message      string `json:"message"`
	RequiredPlan string `json:"required_plan,omitempty"`
}

func WriteJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, ErrorBody{
		Code:    code,
		Message: message,
	})
}

func WritePlanError(w http.ResponseWriter, status int, code, message, requiredPlan string) {
	WriteJSON(w, status, ErrorBody{
		Code:         code,
		Message:      message,
		RequiredPlan: requiredPlan,
	})
}

func DecodeJSON(r *http.Request, dst interface{}) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 3<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("unexpected extra JSON data")
	}
	return nil
}

func ParseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func Round2(v float64) float64 {
	return math.Round(v*100) / 100
}
