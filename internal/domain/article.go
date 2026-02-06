package domain

import "time"

type ArticleType string

const (
	ArticleTypeNews     ArticleType = "news"
	ArticleTypeBlog     ArticleType = "blog"
	ArticleTypeTutorial ArticleType = "tutorial"
	ArticleTypeReview   ArticleType = "review"
)

type Article struct {
	ID          string      `json:"id" db:"id"`
	Title       string      `json:"title" db:"title"`
	Content     string      `json:"content" db:"content"`
	AuthorID    string      `json:"author_id" db:"author_id"`
	Type        ArticleType `json:"type" db:"type"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at" db:"updated_at"`
	PublishedAt *time.Time  `json:"published_at,omitempty" db:"published_at"`
}
