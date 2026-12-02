package handler

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"kumparan-articlesvc/internal/repository"

	"github.com/jackc/pgx/v5/pgconn"
)

type ArticleHandler struct {
	Repository *repository.ArticleRepository
}

type ArticleResponse struct {
	Data       []repository.Article `json:"data"`
	HasMore    bool                 `json:"has_more"`
	NextCursor string               `json:"next_cursor,omitempty"`
}

type ArticleCursor struct {
	CreatedAt time.Time `json:"created_at"`
	ID        string    `json:"id"`
}

func NewArticleHandler(repo *repository.ArticleRepository) *ArticleHandler {
	return &ArticleHandler{
		Repository: repo,
	}
}

func (h *ArticleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var article repository.Article

	err := json.NewDecoder(r.Body).Decode(&article)
	if err != nil {
		http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
		return
	}

	article.ID = strings.TrimSpace(article.ID)
	article.AuthorID = strings.TrimSpace(article.AuthorID)
	article.Title = strings.TrimSpace(article.Title)
	article.Body = strings.TrimSpace(article.Body)

	if article.ID == "" || article.AuthorID == "" ||
		article.Title == "" || article.Body == "" {
		http.Error(w, "Semua field wajib diisi", http.StatusBadRequest)
		return
	}

	createdArticle, err := h.Repository.Create(r.Context(), article)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23503" {
				http.Error(w, "Author tidak ditemukan", http.StatusBadRequest)
				return
			}

			if pgErr.Code == "23505" {
				http.Error(w, "ID artikel sudah digunakan", http.StatusConflict)
				return
			}
		}

		http.Error(w, "Gagal menyimpan artikel", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(createdArticle); err != nil {
		return
	}
}

func (h *ArticleHandler) List(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()

	limit := 20
	if value := params.Get("limit"); value != "" {
		parsedLimit, err := strconv.Atoi(value)
		if err != nil || parsedLimit <= 0 {
			http.Error(w, "Limit harus berupa angka positif", http.StatusBadRequest)
			return
		}
		limit = parsedLimit
	}

	if limit > 100 {
		limit = 100
	}

	filter := repository.ArticleFilter{
		Query:  strings.TrimSpace(params.Get("query")),
		Author: strings.TrimSpace(params.Get("author")),
		Limit:  limit,
	}

	if cursorValue := params.Get("cursor"); cursorValue != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(cursorValue)
		if err != nil {
			http.Error(w, "Cursor tidak valid", http.StatusBadRequest)
			return
		}

		var cursor ArticleCursor
		if err := json.Unmarshal(decoded, &cursor); err != nil ||
			cursor.ID == "" || cursor.CreatedAt.IsZero() {
			http.Error(w, "Cursor tidak valid", http.StatusBadRequest)
			return
		}

		filter.CursorCreatedAt = &cursor.CreatedAt
		filter.CursorID = cursor.ID
	}

	articles, hasMore, err := h.Repository.List(r.Context(), filter)
	if err != nil {
		http.Error(w, "Gagal mengambil artikel", http.StatusInternalServerError)
		return
	}

	response := ArticleResponse{
		Data:    articles,
		HasMore: hasMore,
	}

	if hasMore && len(articles) > 0 {
		lastArticle := articles[len(articles)-1]

		cursor := ArticleCursor{
			CreatedAt: lastArticle.CreatedAt,
			ID:        lastArticle.ID,
		}

		cursorJSON, err := json.Marshal(cursor)
		if err != nil {
			http.Error(w, "Gagal membuat cursor", http.StatusInternalServerError)
			return
		}

		response.NextCursor = base64.RawURLEncoding.EncodeToString(cursorJSON)
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		return
	}
}
