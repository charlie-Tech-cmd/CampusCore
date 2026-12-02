package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"campuscore/internal/models"
)

type PostgresInstitutionRepository struct {
	db *sql.DB
}

func NewPostgresInstitutionRepository(db *sql.DB) *PostgresInstitutionRepository {
	return &PostgresInstitutionRepository{db: db}
}

func (r *PostgresInstitutionRepository) FindActiveIDBySlug(slug string) (int64, error) {
	var id int64
	err := r.db.QueryRow(
		`SELECT id FROM institutions WHERE slug = $1 AND is_active = TRUE`,
		slug,
	).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("institution %q not found", slug)
		}
		return 0, fmt.Errorf("resolve institution: %w", err)
	}
	return id, nil
}

var _ models.InstitutionRepository = (*PostgresInstitutionRepository)(nil)
