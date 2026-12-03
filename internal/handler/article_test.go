
package handler

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"kumparan-articlesvc/internal/database"
	"kumparan-articlesvc/internal/repository"
)

// Menyiapkan handler dan author khusus untuk setiap pengujian.
func setupTestHandler(t *testing.T) (*ArticleHandler, *sql.DB, string, string) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL belum diatur")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := database.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("Gagal menghubungkan database test: %v", err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	authorID := "test-author-" + suffix
	authorName := "Automated Test Author " + suffix

	_, err = db.ExecContext(ctx,
		"INSERT INTO authors (id, name) VALUES ($1, $2)",
		authorID, authorName,
	)
	if err != nil {
		db.Close()
		t.Fatalf("Gagal membuat author test: %v", err)
	}

	t.Cleanup(func() {
		db.Exec("DELETE FROM articles WHERE author_id = $1", authorID)
		db.Exec("DELETE FROM authors WHERE id = $1", authorID)
		db.Close()
	})

	return NewArticleHandler(repository.NewArticleRepository(db)), db, authorID, authorName
}

func TestCreateArticle(t *testing.T) {
	h, _, authorID, _ := setupTestHandler(t)

	payload := fmt.Sprintf(
		`{"id":"test-article-%d","author_id":%q,"title":"Test Article","body":"Testing article creation"}`,
		time.Now().UnixNano(), authorID,
	)

	req := httptest.NewRequest(http.MethodPost, "/articles", bytes.NewBufferString(payload))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("Mengharapkan HTTP 201, mendapatkan %d: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateArticleDuplicateID(t *testing.T) {
	h, _, authorID, _ := setupTestHandler(t)

	articleID := fmt.Sprintf("test-duplicate-%d", time.Now().UnixNano())
	payload := fmt.Sprintf(
		`{"id":%q,"author_id":%q,"title":"Test Article","body":"Testing duplicate ID"}`,
		articleID, authorID,
	)

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/articles", bytes.NewBufferString(payload))
		rec := httptest.NewRecorder()
		h.Create(rec, req)

		expectedStatus := http.StatusCreated
		if i == 1 {
			expectedStatus = http.StatusConflict
		}

		if rec.Code != expectedStatus {
			t.Fatalf("Percobaan %d: mengharapkan HTTP %d, mendapatkan %d",
				i+1, expectedStatus, rec.Code)
		}
	}
}

func TestListArticlesByAuthor(t *testing.T) {
	h, db, authorID, authorName := setupTestHandler(t)

	for i := 1; i <= 2; i++ {
		articleID := fmt.Sprintf("test-list-%d-%d", time.Now().UnixNano(), i)
		_, err := db.Exec(
			`INSERT INTO articles (id, author_id, title, body)
			 VALUES ($1, $2, $3, $4)`,
			articleID, authorID, "Test Article", "Testing author filter",
		)
		if err != nil {
			t.Fatalf("Gagal membuat artikel test: %v", err)
		}
	}

	req := httptest.NewRequest(
		http.MethodGet,
		"/articles?author="+url.QueryEscape(authorName),
		nil,
	)
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Mengharapkan HTTP 200, mendapatkan %d: %s", rec.Code, rec.Body.String())
	}

	var response ArticleResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Gagal membaca respons JSON: %v", err)
	}

	if len(response.Data) != 2 {
		t.Fatalf("Mengharapkan 2 artikel, mendapatkan %d", len(response.Data))
	}
}

func TestListArticlesInvalidCursor(t *testing.T) {
	h, _, _, _ := setupTestHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/articles?cursor=abc123", nil)
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("Mengharapkan HTTP 400, mendapatkan %d", rec.Code)
	}
}
