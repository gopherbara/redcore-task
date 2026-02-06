package postgres_storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"redcore-task/internal/domain"
	"redcore-task/internal/repository"

	"github.com/lib/pq"
)

type PostgresArticleStorage struct {
	db *sql.DB
}

func NewPostgresArticleStorage(db *sql.DB) *PostgresArticleStorage {
	return &PostgresArticleStorage{
		db: db,
	}
}

func (s *PostgresArticleStorage) Create(ctx context.Context, article *domain.Article) error {
	query := `INSERT INTO articles (id, title, content, author_id, type, published_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING created_at, updated_at`
	err := s.db.QueryRowContext(ctx, query,
		article.ID, article.Title, article.Content, article.AuthorID, article.Type, article.PublishedAt,
	).Scan(&article.CreatedAt, &article.UpdatedAt)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23503" && pqErr.Constraint == "fk_author" {
				return repository.ErrAuthorNotFound
			}
		}
		return fmt.Errorf("failed to insert article: %w", err)
	}

	return nil
}

func (s *PostgresArticleStorage) GetByID(ctx context.Context, id string) (*domain.Article, error) {
	query := `SELECT id, title, content, author_id, type, created_at, updated_at, published_at FROM articles WHERE id = $1`

	article := &domain.Article{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&article.ID, &article.Title, &article.Content, &article.AuthorID,
		&article.Type, &article.CreatedAt, &article.UpdatedAt, &article.PublishedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repository.ErrArticleNotFound
		}
		return nil, fmt.Errorf("failed to get article: %w", err)
	}

	return article, nil
}

func (s *PostgresArticleStorage) ListByAuthor(ctx context.Context, authorID string) ([]*domain.Article, error) {
	query := `SELECT id, title, content, author_id, type, created_at, updated_at, published_at FROM articles WHERE author_id = $1 ORDER BY created_at DESC`

	rows, err := s.db.QueryContext(ctx, query, authorID)
	if err != nil {
		return nil, fmt.Errorf("failed to list articles by author: %w", err)
	}
	defer rows.Close()

	var articles []*domain.Article
	for rows.Next() {
		article := &domain.Article{}
		if err := rows.Scan(
			&article.ID, &article.Title, &article.Content, &article.AuthorID,
			&article.Type, &article.CreatedAt, &article.UpdatedAt, &article.PublishedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan article: %w", err)
		}
		articles = append(articles, article)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating articles: %w", err)
	}

	return articles, nil
}
