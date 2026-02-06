package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"redcore-task/internal/usecase"

	"github.com/go-chi/chi"
)

type ArticleHandler struct {
	useCase usecase.ArticleUseCase
}

func NewArticleHandler(useCase usecase.ArticleUseCase) *ArticleHandler {
	return &ArticleHandler{
		useCase: useCase,
	}
}

func (h *ArticleHandler) RegisterRoutes(r chi.Router) {
	r.Post("/article", h.createArticle)
	r.Get("/article/{id}", h.getArticle)
}

func (h *ArticleHandler) createArticle(w http.ResponseWriter, r *http.Request) {
	var req CreateArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := req.Validate(); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	params := &usecase.CreateArticleParams{
		Title:       req.Title,
		Content:     req.Content,
		AuthorID:    req.AuthorID,
		ArticleType: req.Type,
	}

	article, err := h.useCase.CreateArticle(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, newArticleResponse(article))
}

func (h *ArticleHandler) getArticle(w http.ResponseWriter, r *http.Request) {
	id := getIDParam(r, "id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "id is required")
		return
	}

	article, err := h.useCase.GetArticle(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, newArticleDetailResponse(article))
}

func (h *ArticleHandler) handleError(w http.ResponseWriter, err error) {
	if errors.Is(err, usecase.ErrArticleNotFound) {
		respondError(w, http.StatusNotFound, "article not found")
		return
	}
	if errors.Is(err, usecase.ErrAuthorNotFound) {
		respondError(w, http.StatusUnprocessableEntity, "author does not exist")
		return
	}
	respondError(w, http.StatusInternalServerError, err.Error())
}
