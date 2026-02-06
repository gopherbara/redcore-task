package postgres_storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"redcore-task/internal/domain"
	"redcore-task/internal/repository"
)

type PostgresAuthorStorage struct {
	db *sql.DB
}

func NewPostgresAuthorStorage(db *sql.DB) *PostgresAuthorStorage {
	return &PostgresAuthorStorage{
		db: db,
	}
}

func (s *PostgresAuthorStorage) Create(ctx context.Context, author *domain.Author) error {
	query := `INSERT INTO authors (id, name, date_of_birth, country_code) VALUES ($1, $2, $3, $4) RETURNING created_at, updated_at`

	var dateOfBirth interface{}
	if author.DateOfBirth != nil {
		dateOfBirth = author.DateOfBirth
	} else {
		dateOfBirth = nil
	}

	var countryCode interface{}
	if author.CountryCode != nil {
		countryCode = author.CountryCode
	} else {
		countryCode = nil
	}

	err := s.db.QueryRowContext(ctx, query,
		author.ID, author.Name, dateOfBirth, countryCode,
	).Scan(&author.CreatedAt, &author.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to insert author: %w", err)
	}

	return nil
}

func (s *PostgresAuthorStorage) GetByID(ctx context.Context, id string) (*domain.Author, error) {
	query := `SELECT id, name, date_of_birth, country_code, created_at, updated_at FROM authors WHERE id = $1`

	author := &domain.Author{}
	var dateOfBirth sql.NullTime
	var countryCode sql.NullString

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&author.ID, &author.Name, &dateOfBirth,
		&countryCode, &author.CreatedAt, &author.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repository.ErrAuthorNotFound
		}
		return nil, fmt.Errorf("failed to get author: %w", err)
	}

	if dateOfBirth.Valid {
		author.DateOfBirth = &dateOfBirth.Time
	}

	if countryCode.Valid {
		author.CountryCode = &countryCode.String
	}

	return author, nil
}
