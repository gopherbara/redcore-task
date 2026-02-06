package domain

import "time"

type Author struct {
	ID          string     `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	DateOfBirth *time.Time `json:"date_of_birth,omitempty" db:"date_of_birth"`
	CountryCode *string    `json:"country_code,omitempty" db:"country_code"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}
