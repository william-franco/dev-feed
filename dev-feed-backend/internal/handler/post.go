package handler

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/william-franco/dev-feed-backend/internal/auth"
	"github.com/william-franco/dev-feed-backend/internal/httputil"
	"github.com/william-franco/dev-feed-backend/internal/middleware"
	"github.com/william-franco/dev-feed-backend/internal/model"
	"github.com/william-franco/dev-feed-backend/internal/store"
)

type postRequest struct {
	Title     string  `json:"title"`
	Content   *string `json:"content"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type postUpdateRequest struct {
	Title     *string  `json:"title"`
	Content   *string  `json:"content"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

// Referências de tipo usadas pelas anotações Swagger deste arquivo.
var (
	_ model.Post
	_ model.DeletePostResponse
)

// ListPosts godoc
// @Summary   Lista posts (público)
// @Tags      Posts
// @Produce   json
// @Success   200 {array} model.Post
// @Failure   500 {object} httputil.ErrorBody
// @Router    /api/v1/posts [get]
func (h *Handler) ListPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := h.store.ListPosts(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, posts)
}

// GetPost godoc
// @Summary   Detalhe de um post (público)
// @Tags      Posts
// @Produce   json
// @Param     id path int true "ID do post"
// @Success   200 {object} model.Post
// @Failure   404
// @Router    /api/v1/posts/{id} [get]
func (h *Handler) GetPost(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	post, err := h.store.PostByID(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, post)
}

// CreatePost godoc
// @Summary   Cria um post
// @Tags      Posts
// @Accept    json
// @Produce   json
// @Security  BearerAuth
// @Param     body body postRequest true "Post"
// @Success   201 {object} model.Post
// @Failure   400 {object} httputil.ErrorBody
// @Router    /api/v1/posts [post]
func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	var req postRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if isBlank(req.Title) {
		httputil.WriteError(w, http.StatusBadRequest, "Title is required.")
		return
	}
	post, err := h.store.CreatePost(r.Context(), userID, strings.TrimSpace(req.Title),
		trimPtr(req.Content), req.Latitude, req.Longitude)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/v1/posts/%d", post.ID))
	httputil.WriteJSON(w, http.StatusCreated, post)
}

// UpdatePost godoc
// @Summary   Atualiza um post do próprio usuário
// @Tags      Posts
// @Accept    json
// @Produce   json
// @Security  BearerAuth
// @Param     id path int true "ID do post"
// @Param     body body postUpdateRequest true "Alterações"
// @Success   200 {object} model.Post
// @Failure   403
// @Failure   404
// @Router    /api/v1/posts/{id} [put]
func (h *Handler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	id, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	var req postUpdateRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	ctx := r.Context()
	post, err := h.store.PostByID(ctx, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if post.Author.AuthorID != userID {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	if req.Title != nil && !isBlank(*req.Title) {
		post.Title = strings.TrimSpace(*req.Title)
	}
	if req.Content != nil {
		post.Content = strings.TrimSpace(*req.Content)
	}
	if req.Latitude != nil {
		post.Latitude = *req.Latitude
	}
	if req.Longitude != nil {
		post.Longitude = *req.Longitude
	}

	updated, err := h.store.SavePost(ctx, post, time.Now().UTC())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, updated)
}

// DeletePost godoc
// @Summary   Remove um post do próprio usuário
// @Tags      Posts
// @Produce   json
// @Security  BearerAuth
// @Param     id path int true "ID do post"
// @Success   200 {object} model.DeletePostResponse
// @Failure   403
// @Failure   404
// @Router    /api/v1/posts/{id} [delete]
func (h *Handler) DeletePost(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	id, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	post, err := h.store.PostByID(ctx, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if post.Author.AuthorID != userID {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if err := h.store.DeletePost(ctx, id); err != nil {
		if err == store.ErrNotFound {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, model.DeletePostResponse{
		Title:       "Post excluido",
		Description: fmt.Sprintf("O post %s foi removido permanentemente", post.Title),
	})
}

// trimPtr devolve o texto sem espaços das bordas, ou vazio quando o campo é nulo.
func trimPtr(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}
