package postgres_storage

import (
	"context"
	"errors"
	"log"
	"time"

	"redcore-task/internal/domain"
	"redcore-task/internal/repository"
)

type RetryArticleDecorator struct {
	repository repository.ArticleRepository
	maxRetries int
	retryDelay time.Duration
}

func NewRetryArticleDecorator(repo repository.ArticleRepository, maxRetries int, retryDelay time.Duration) repository.ArticleRepository {
	return &RetryArticleDecorator{
		repository: repo,
		maxRetries: maxRetries,
		retryDelay: retryDelay,
	}
}

func (d *RetryArticleDecorator) Create(ctx context.Context, article *domain.Article) error {
	return d.retry(func() error {
		return d.repository.Create(ctx, article)
	})
}

func (d *RetryArticleDecorator) GetByID(ctx context.Context, id string) (*domain.Article, error) {
	var result *domain.Article
	err := d.retry(func() error {
		var err error
		result, err = d.repository.GetByID(ctx, id)
		return err
	})
	return result, err
}

func (d *RetryArticleDecorator) retry(operation func() error) error {
	var err error
	for attempt := 0; attempt <= d.maxRetries; attempt++ {
		err = operation()
		if err == nil {
			return nil
		}

		if !isRetriableError(err) {
			return err
		}

		if attempt < d.maxRetries {
			log.Printf("Operation failed, retrying in %v (attempt %d/%d): %v",
				d.retryDelay, attempt+1, d.maxRetries, err)

			time.Sleep(d.retryDelay)
		}
	}
	return err
}

func isRetriableError(err error) bool {
	if errors.Is(err, repository.ErrArticleNotFound) {
		return false
	}

	if errors.Is(err, repository.ErrAuthorNotFound) {
		return false
	}

	return true
}
