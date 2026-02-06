package repository

import (
	"context"
	"errors"
	"redcore-task/internal/domain"
)

var ErrArticleNotFound = errors.New("article not found")

type ArticleRepository interface {
	Create(ctx context.Context, article *domain.Article) error
	GetByID(ctx context.Context, id string) (*domain.Article, error)
}
