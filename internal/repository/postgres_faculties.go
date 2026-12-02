package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"campuscore/internal/models"
)

// PostgresFacultyRepository manages faculty persistence.
type PostgresFacultyRepository struct {
	db *sql.DB
}

// NewPostgresFacultyRepository creates a faculty repository.
func NewPostgresFacultyRepository(db *sql.DB) *PostgresFacultyRepository {
	return &PostgresFacultyRepository{
		db: db,
	}
}

// Create inserts a faculty.
func (r *PostgresFacultyRepository) Create(faculty *models.Faculty) error {
	query := `
		INSERT INTO faculties
		(
			institution_id,
			code,
			name,
			description,
			is_active
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at;
	`

	err := r.db.QueryRow(
		query,
		faculty.InstitutionID,
		faculty.Code,
		faculty.Name,
		faculty.Description,
		faculty.IsActive,
	).Scan(&faculty.ID, &faculty.CreatedAt, &faculty.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create faculty: %w", err)
	}

	return nil
}

// FindByID retrieves a faculty by ID.
func (r *PostgresFacultyRepository) FindByID(institutionID int64, id int) (*models.Faculty, error) {
	query := `
		SELECT
			id,
			institution_id,
			code,
			name,
			description,
			is_active,
			created_at,
			updated_at
		FROM faculties
		WHERE institution_id = $1 AND id = $2
		LIMIT 1;
	`

	var faculty models.Faculty

	err := r.db.QueryRow(query, institutionID, id).Scan(
		&faculty.ID,
		&faculty.InstitutionID,
		&faculty.Code,
		&faculty.Name,
		&faculty.Description,
		&faculty.IsActive,
		&faculty.CreatedAt,
		&faculty.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("faculty not found")
		}
		return nil, fmt.Errorf("failed to retrieve faculty: %w", err)
	}

	return &faculty, nil
}

// FindByCode retrieves a faculty by code.
func (r *PostgresFacultyRepository) FindByCode(institutionID int64, code string) (*models.Faculty, error) {
	query := `
		SELECT
			id,
			institution_id,
			code,
			name,
			description,
			is_active,
			created_at,
			updated_at
		FROM faculties
		WHERE institution_id = $1 AND code = $2
		LIMIT 1;
	`

	var faculty models.Faculty

	err := r.db.QueryRow(query, institutionID, code).Scan(
		&faculty.ID,
		&faculty.InstitutionID,
		&faculty.Code,
		&faculty.Name,
		&faculty.Description,
		&faculty.IsActive,
		&faculty.CreatedAt,
		&faculty.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("faculty not found")
		}
		return nil, fmt.Errorf("failed to retrieve faculty: %w", err)
	}

	return &faculty, nil
}

// List retrieves all faculties.
func (r *PostgresFacultyRepository) List(institutionID int64) ([]models.Faculty, error) {
	query := `
		SELECT
			id,
			institution_id,
			code,
			name,
			description,
			is_active,
			created_at,
			updated_at
		FROM faculties
		WHERE institution_id = $1
		ORDER BY name;
	`

	rows, err := r.db.Query(query, institutionID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve faculties: %w", err)
	}
	defer rows.Close()

	var faculties []models.Faculty

	for rows.Next() {
		var faculty models.Faculty

		if err := rows.Scan(
			&faculty.ID,
			&faculty.InstitutionID,
			&faculty.Code,
			&faculty.Name,
			&faculty.Description,
			&faculty.IsActive,
			&faculty.CreatedAt,
			&faculty.UpdatedAt,
		); err != nil {
			return nil, err
		}

		faculties = append(faculties, faculty)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return faculties, nil
}

// Update modifies a faculty.
func (r *PostgresFacultyRepository) Update(faculty *models.Faculty) error {
	query := `
		UPDATE faculties
		SET
			code = $3,
			name = $4,
			description = $5,
			is_active = $6
		WHERE institution_id = $1 AND id = $2;
	`

	result, err := r.db.Exec(
		query,
		faculty.InstitutionID,
		faculty.ID,
		faculty.Code,
		faculty.Name,
		faculty.Description,
		faculty.IsActive,
	)

	if err != nil {
		return fmt.Errorf("failed to update faculty: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("faculty not found")
	}

	return nil
}

// Delete removes a faculty.
func (r *PostgresFacultyRepository) Delete(institutionID int64, id int) error {
	query := `
		DELETE FROM faculties
		WHERE institution_id = $1 AND id = $2;
	`

	result, err := r.db.Exec(query, institutionID, id)
	if err != nil {
		return fmt.Errorf("failed to delete faculty: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("faculty not found")
	}

	return nil
}
