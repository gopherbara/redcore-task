package handler

import (
	"errors"
	"redcore-task/internal/domain"
	"time"
)

var (
	ErrTitleRequired      = errors.New("title is required")
	ErrAuthorIDRequired   = errors.New("author_id is required")
	ErrInvalidArticleType = errors.New("invalid article type")
	ErrNameRequired       = errors.New("name is required")
	ErrInvalidDateOfBirth = errors.New("invalid date_of_birth format, expected YYYY-MM-DD")
)

type CreateArticleRequest struct {
	Title    string             `json:"title"`
	Content  string             `json:"content"`
	AuthorID string             `json:"author_id"`
	Type     domain.ArticleType `json:"type"`
}

func (req *CreateArticleRequest) Validate() error {
	if req.Title == "" {
		return ErrTitleRequired
	}

	if req.AuthorID == "" {
		return ErrAuthorIDRequired
	}

	if req.Type != "" && !isValidArticleType(req.Type) {
		return ErrInvalidArticleType
	}

	return nil
}

type CreateAuthorRequest struct {
	Name        string  `json:"name"`
	DateOfBirth *string `json:"date_of_birth,omitempty"`
	CountryCode *string `json:"country_code,omitempty"`

	NormalizedDateOfBirth *time.Time `json:"-"`
}

func (req *CreateAuthorRequest) Validate() error {
	if req.Name == "" {
		return ErrNameRequired
	}

	// Normalize and validate date of birth
	if req.DateOfBirth != nil && *req.DateOfBirth != "" {
		parsed, err := time.Parse("2006-01-02", *req.DateOfBirth)
		if err != nil {
			return ErrInvalidDateOfBirth
		}

		req.NormalizedDateOfBirth = &parsed
	}

	return nil
}

func isValidArticleType(articleType domain.ArticleType) bool {
	return articleType != domain.ArticleTypeNews && articleType != domain.ArticleTypeBlog &&
		articleType != domain.ArticleTypeTutorial && articleType != domain.ArticleTypeReview
}
