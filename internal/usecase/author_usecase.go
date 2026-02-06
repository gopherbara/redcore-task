package usecase

import (
	"context"
	"fmt"
	"redcore-task/internal/domain"
	"redcore-task/internal/service"
	"time"
)

type CreateAuthorParams struct {
	Name        string
	DateOfBirth *time.Time
	CountryCode *string
}

type AuthorUseCase interface {
	CreateAuthor(ctx context.Context, params *CreateAuthorParams) (*domain.Author, error)
	GetAuthor(ctx context.Context, id string) (*domain.Author, error)
}

type authorUseCase struct {
	service service.AuthorService
}

func NewAuthorUseCase(service service.AuthorService) AuthorUseCase {
	return &authorUseCase{
		service: service,
	}
}

func (uc *authorUseCase) CreateAuthor(ctx context.Context, params *CreateAuthorParams) (*domain.Author, error) {
	author, err := uc.service.CreateAuthor(ctx, &service.CreateAuthorParams{
		Name:        params.Name,
		DateOfBirth: params.DateOfBirth,
		CountryCode: params.CountryCode,
	})
	if err != nil {
		return nil, fmt.Errorf("create author use case failed: %w", err)
	}

	return author, nil
}

func (uc *authorUseCase) GetAuthor(ctx context.Context, id string) (*domain.Author, error) {
	return uc.service.GetAuthor(ctx, id)
}
