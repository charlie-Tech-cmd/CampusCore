package models

type Institution struct {
	ID       int64  `json:"id" db:"id"`
	Slug     string `json:"slug" db:"slug"`
	Name     string `json:"name" db:"name"`
	IsActive bool   `json:"is_active" db:"is_active"`
}

type InstitutionRepository interface {
	FindActiveIDBySlug(slug string) (int64, error)
}
