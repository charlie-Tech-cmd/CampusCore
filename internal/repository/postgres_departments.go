package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"campuscore/internal/models"
)

// PostgresDepartmentRepository manages department persistence.
type PostgresDepartmentRepository struct {
	db *sql.DB
}

// NewPostgresDepartmentRepository creates a department repository.
func NewPostgresDepartmentRepository(db *sql.DB) *PostgresDepartmentRepository {
	return &PostgresDepartmentRepository{
		db: db,
	}
}

// Create inserts a new department.
func (r *PostgresDepartmentRepository) Create(department *models.Department) error {
	query := `
		INSERT INTO departments (institution_id, code, name, faculty_id, description)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, is_active, created_at, updated_at;
	`

	err := r.db.QueryRow(
		query,
		department.InstitutionID,
		department.Code,
		department.Name,
		department.FacultyID,
		department.Description,
	).Scan(
		&department.ID,
		&department.IsActive,
		&department.CreatedAt,
		&department.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create department: %w", err)
	}

	return nil
}

// FindByID retrieves a department by its ID.
func (r *PostgresDepartmentRepository) FindByID(institutionID int64, id int) (*models.Department, error) {
	query := `
		SELECT id, code, name, faculty_id, description, is_active, created_at, updated_at
		FROM departments
		WHERE institution_id = $1 AND id = $2
		LIMIT 1;
	`

	var department models.Department

	err := r.db.QueryRow(query, institutionID, id).Scan(
		&department.ID,
		&department.Code,
		&department.Name,
		&department.FacultyID,
		&department.Description,
		&department.IsActive,
		&department.CreatedAt,
		&department.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("department not found")
		}
		return nil, fmt.Errorf("failed to retrieve department: %w", err)
	}

	return &department, nil
}

// FindByCode retrieves a department by its unique code.
func (r *PostgresDepartmentRepository) FindByCode(institutionID int64, code string) (*models.Department, error) {
	query := `
		SELECT
			id,
			code,
			name,
			faculty_id,
			description,
			is_active,
			created_at,
			updated_at
		FROM departments
		WHERE institution_id = $1 AND code = $2
		LIMIT 1;
	`

	var department models.Department

	err := r.db.QueryRow(query, institutionID, code).Scan(
		&department.ID,
		&department.Code,
		&department.Name,
		&department.FacultyID,
		&department.Description,
		&department.IsActive,
		&department.CreatedAt,
		&department.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("department not found")
		}
		return nil, fmt.Errorf("failed to retrieve department: %w", err)
	}

	return &department, nil
}

// FindAll retrieves all departments.
func (r *PostgresDepartmentRepository) List(institutionID int64) ([]models.Department, error) {
	query := `
		SELECT id, code, name, faculty_id, description, is_active, created_at, updated_at
		FROM departments
		WHERE institution_id = $1
		ORDER BY name;
	`

	rows, err := r.db.Query(query, institutionID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve departments: %w", err)
	}
	defer rows.Close()

	var departments []models.Department

	for rows.Next() {
		var department models.Department

		if err := rows.Scan(
			&department.ID,
			&department.Code,
			&department.Name,
			&department.FacultyID,
			&department.Description,
			&department.IsActive,
			&department.CreatedAt,
			&department.UpdatedAt,
		); err != nil {
			return nil, err
		}

		departments = append(departments, department)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return departments, nil
}

// Update modifies an existing department.
func (r *PostgresDepartmentRepository) Update(department *models.Department) error {
	query := `
		UPDATE departments
		SET
			code = $3,
			name = $4,
			faculty_id = $5,
			description = $6
		WHERE institution_id = $1 AND id = $2;
	`

	result, err := r.db.Exec(
		query,
		department.InstitutionID,
		department.ID,
		department.Code,
		department.Name,
		department.FacultyID,
		department.Description,
	)

	if err != nil {
		return fmt.Errorf("failed to update department: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("department not found")
	}

	return nil
}

// Delete removes a department.
func (r *PostgresDepartmentRepository) Delete(institutionID int64, id int) error {
	query := `
		DELETE FROM departments
		WHERE institution_id = $1 AND id = $2;
	`

	result, err := r.db.Exec(query, institutionID, id)
	if err != nil {
		return fmt.Errorf("failed to delete department: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("department not found")
	}

	return nil
}
