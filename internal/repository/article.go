package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Article struct {
	ID        string    `json:"id"`
	AuthorID  string    `json:"author_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type ArticleRepository struct {
	DB *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{
		DB: db,
	}
}

func (r *ArticleRepository) Create(ctx context.Context, article Article) (Article, error) {
	query := `
		INSERT INTO articles (id, author_id, title, body)
		VALUES ($1, $2, $3, $4)
		RETURNING id, author_id, title, body, created_at
	`

	err := r.DB.QueryRowContext(
		ctx,
		query,
		article.ID,
		article.AuthorID,
		article.Title,
		article.Body,
	).Scan(
		&article.ID,
		&article.AuthorID,
		&article.Title,
		&article.Body,
		&article.CreatedAt,
	)

	if err != nil {
		return Article{}, err
	}

	return article, nil
}

type ArticleFilter struct {
	Query           string
	Author          string
	Limit           int
	CursorCreatedAt *time.Time
	CursorID        string
}

func (r *ArticleRepository) List(
	ctx context.Context,
	filter ArticleFilter,
) ([]Article, bool, error) {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}

	if filter.Limit > 100 {
		filter.Limit = 100
	}

	query := `
		SELECT a.id, a.author_id, a.title, a.body, a.created_at
		FROM articles a
		WHERE 1 = 1
	`

	args := []interface{}{}
	argPosition := 1

	if strings.TrimSpace(filter.Query) != "" {
		query += fmt.Sprintf(
			" AND a.search_vector @@ plainto_tsquery('simple', $%d)",
			argPosition,
		)
		args = append(args, filter.Query)
		argPosition++
	}

	if strings.TrimSpace(filter.Author) != "" {
		query += fmt.Sprintf(`
			AND EXISTS (
				SELECT 1
				FROM authors au
				WHERE au.id = a.author_id
				AND LOWER(au.name) = LOWER($%d)
			)
		`, argPosition)

		args = append(args, filter.Author)
		argPosition++
	}

	if filter.CursorCreatedAt != nil && filter.CursorID != "" {
		query += fmt.Sprintf(
			" AND (a.created_at, a.id) < ($%d, $%d)",
			argPosition,
			argPosition+1,
		)

		args = append(args, *filter.CursorCreatedAt, filter.CursorID)
		argPosition += 2
	}

	query += fmt.Sprintf(
		" ORDER BY a.created_at DESC, a.id DESC LIMIT $%d",
		argPosition,
	)

	args = append(args, filter.Limit+1)

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	articles := []Article{}

	for rows.Next() {
		var article Article

		err := rows.Scan(
			&article.ID,
			&article.AuthorID,
			&article.Title,
			&article.Body,
			&article.CreatedAt,
		)
		if err != nil {
			return nil, false, err
		}

		articles = append(articles, article)
	}

	if err := rows.Err(); err != nil {
		return nil, false, err
	}

	hasMore := len(articles) > filter.Limit

	if hasMore {
		articles = articles[:filter.Limit]
	}

	return articles, hasMore, nil
}
