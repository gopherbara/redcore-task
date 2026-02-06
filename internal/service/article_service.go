package service

import (
	"context"
	"errors"
	"fmt"
	"redcore-task/internal/domain"
	"redcore-task/internal/repository"

	"github.com/google/uuid"
)

var ErrAuthorNotFound = errors.New("author not found")

type CreateArticleParams struct {
	Title       string
	Content     string
	AuthorID    string
	ArticleType domain.ArticleType
}

type ArticleService interface {
	CreateArticle(ctx context.Context, params *CreateArticleParams) (*domain.Article, error)
	GetArticle(ctx context.Context, id string) (*domain.Article, error)
}

type articleService struct {
	repo       repository.ArticleRepository
	authorRepo repository.AuthorRepository
}

func NewArticleService(repo repository.ArticleRepository, authorRepo repository.AuthorRepository) ArticleService {
	return &articleService{
		repo:       repo,
		authorRepo: authorRepo,
	}
}

func (s *articleService) CreateArticle(ctx context.Context, params *CreateArticleParams) (*domain.Article, error) {
	if _, err := s.authorRepo.GetByID(ctx, params.AuthorID); err != nil {
		if errors.Is(err, repository.ErrAuthorNotFound) {
			return nil, ErrAuthorNotFound
		}

		return nil, fmt.Errorf("failed to validate author: %w", err)
	}

	article := &domain.Article{
		ID:       uuid.New().String(),
		Title:    params.Title,
		Content:  params.Content,
		AuthorID: params.AuthorID,
		Type:     params.ArticleType,
	}

	if err := s.repo.Create(ctx, article); err != nil {
		return nil, fmt.Errorf("failed to create article: %w", err)
	}

	return article, nil
}

func (s *articleService) GetArticle(ctx context.Context, id string) (*domain.Article, error) {
	article, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get article: %w", err)
	}

	return article, nil
}
