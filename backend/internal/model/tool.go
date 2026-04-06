package model

import (
	"time"

	"github.com/google/uuid"
)

// Tool - TUR aracı
type Tool struct {
	ID             uuid.UUID  `json:"id" db:"id"`
	Name           string     `json:"name" db:"name"`
	Slug           string     `json:"slug" db:"slug"`
	Category       string     `json:"category" db:"category"`
	URL            string     `json:"url" db:"url"`
	Description    string     `json:"description" db:"description"`
	DescriptionEN  *string    `json:"description_en,omitempty" db:"description_en"`
	DescriptionAR  *string    `json:"description_ar,omitempty" db:"description_ar"`
	DescriptionRU  *string    `json:"description_ru,omitempty" db:"description_ru"`
	TunRepo        *string    `json:"tun_repo,omitempty" db:"tun_repo"`
	Votes          int        `json:"votes" db:"votes"`
	IsActive       bool       `json:"is_active" db:"is_active"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
}

// Category - Araç kategorisi
type Category struct {
	ID       uuid.UUID `json:"id" db:"id"`
	Name     string    `json:"name" db:"name"`
	Slug     string    `json:"slug" db:"slug"`
	RepoURL  *string   `json:"repo_url" db:"repo_url"`
	ToolCount int      `json:"tool_count" db:"tool_count"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
