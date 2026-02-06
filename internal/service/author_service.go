package service

import (
	"context"
	"fmt"
	"redcore-task/internal/domain"
	"redcore-task/internal/repository"
	"time"

	"github.com/google/uuid"
)

type CreateAuthorParams struct {
	Name        string
	DateOfBirth *time.Time
	CountryCode *string
}

type AuthorService interface {
	CreateAuthor(ctx context.Context, params *CreateAuthorParams) (*domain.Author, error)
	GetAuthor(ctx context.Context, id string) (*domain.Author, error)
}

type authorService struct {
	repo repository.AuthorRepository
}

func NewAuthorService(repo repository.AuthorRepository) AuthorService {
	return &authorService{
		repo: repo,
	}
}

func (s *authorService) CreateAuthor(ctx context.Context, params *CreateAuthorParams) (*domain.Author, error) {
	author := &domain.Author{
		ID:          uuid.New().String(),
		Name:        params.Name,
		DateOfBirth: params.DateOfBirth,
		CountryCode: params.CountryCode,
	}

	if err := s.repo.Create(ctx, author); err != nil {
		return nil, fmt.Errorf("failed to create author: %w", err)
	}

	return author, nil
}

func (s *authorService) GetAuthor(ctx context.Context, id string) (*domain.Author, error) {
	author, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get author: %w", err)
	}
	return author, nil
}
