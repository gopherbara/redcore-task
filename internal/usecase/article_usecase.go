package usecase

import (
	"context"
	"errors"
	"fmt"
	"redcore-task/internal/domain"
	"redcore-task/internal/service"
)

type CreateArticleParams struct {
	Title       string
	Content     string
	AuthorID    string
	ArticleType domain.ArticleType
}

type ArticleUseCase interface {
	CreateArticle(ctx context.Context, params *CreateArticleParams) (*domain.Article, error)
	GetArticle(ctx context.Context, id string) (*domain.Article, error)
}

type articleUseCase struct {
	service service.ArticleService
}

func NewArticleUseCase(service service.ArticleService) ArticleUseCase {
	return &articleUseCase{
		service: service,
	}
}

func (uc *articleUseCase) CreateArticle(ctx context.Context, params *CreateArticleParams) (*domain.Article, error) {
	article, err := uc.service.CreateArticle(ctx, &service.CreateArticleParams{
		Title:       params.Title,
		Content:     params.Content,
		AuthorID:    params.AuthorID,
		ArticleType: params.ArticleType,
	})
	if err != nil {
		if errors.Is(err, service.ErrAuthorNotFound) {
			return nil, ErrAuthorNotFound
		}

		return nil, fmt.Errorf("create article use case failed: %w", err)
	}

	return article, nil
}

func (uc *articleUseCase) GetArticle(ctx context.Context, id string) (*domain.Article, error) {
	return uc.service.GetArticle(ctx, id)
}
