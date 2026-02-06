package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func getIDParam(r *http.Request, paramName string) string {
	return chi.URLParam(r, paramName)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, ErrorResponse{Error: message})
}
