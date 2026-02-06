package repository

import (
	"context"
	"errors"
	"redcore-task/internal/domain"
)

var ErrAuthorNotFound = errors.New("author not found")

type AuthorRepository interface {
	Create(ctx context.Context, author *domain.Author) error
	GetByID(ctx context.Context, id string) (*domain.Author, error)
}
