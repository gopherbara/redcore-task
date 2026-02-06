package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"redcore-task/internal/usecase"

	"github.com/go-chi/chi"
)

type AuthorHandler struct {
	useCase usecase.AuthorUseCase
}

func NewAuthorHandler(useCase usecase.AuthorUseCase) *AuthorHandler {
	return &AuthorHandler{
		useCase: useCase,
	}
}

func (h *AuthorHandler) RegisterRoutes(r chi.Router) {
	r.Route("/author", func(r chi.Router) {
		r.Post("/", h.createAuthor)
		r.Get("/{id}", h.getAuthor)
	})
}

func (h *AuthorHandler) createAuthor(w http.ResponseWriter, r *http.Request) {
	var req CreateAuthorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := req.Validate(); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	params := &usecase.CreateAuthorParams{
		Name:        req.Name,
		DateOfBirth: req.NormalizedDateOfBirth,
		CountryCode: req.CountryCode,
	}

	author, err := h.useCase.CreateAuthor(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, author)
}

func (h *AuthorHandler) getAuthor(w http.ResponseWriter, r *http.Request) {
	id := getIDParam(r, "id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "id is required")
		return
	}

	author, err := h.useCase.GetAuthor(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, author)
}

func (h *AuthorHandler) handleError(w http.ResponseWriter, err error) {
	if errors.Is(err, usecase.ErrAuthorNotFound) {
		respondError(w, http.StatusNotFound, "author not found")
		return
	}
	respondError(w, http.StatusInternalServerError, err.Error())
}
