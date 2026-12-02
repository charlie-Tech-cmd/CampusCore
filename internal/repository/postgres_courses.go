package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"campuscore/internal/models"

	"github.com/lib/pq"
)

// PostgresCourseRepository implements models.CourseRepository.
type PostgresCourseRepository struct {
	db *sql.DB
}

// NewPostgresCourseRepository creates a new course repository.
func NewPostgresCourseRepository(db *sql.DB) *PostgresCourseRepository {
	return &PostgresCourseRepository{db: db}
}

// Create inserts a new course.
func (r *PostgresCourseRepository) Create(course *models.Course) error {
	query := `
		INSERT INTO courses (
			code,
			institution_id,
			title,
			description,
			credit_units,
			department_id,
			level,
			semester,
			max_capacity,
			current_enrolled,
			is_active
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11);
	`

	_, err := r.db.Exec(
		query,
		course.Code,
		course.InstitutionID,
		course.Title,
		course.Description,
		course.CreditUnits,
		course.DepartmentID,
		course.Level,
		course.Semester,
		course.MaxCapacity,
		course.CurrentEnrolled,
		course.IsActive,
	)

	if err != nil {
		return fmt.Errorf("failed to create course: %w", err)
	}

	return nil
}

// FindByCode returns a course by its code.
func (r *PostgresCourseRepository) FindByCode(institutionID int64, code string) (*models.Course, error) {
	query := `
		SELECT
			code,
			institution_id,
			title,
			description,
			credit_units,
			department_id,
			level,
			semester,
			max_capacity,
			current_enrolled,
			is_active
		FROM courses
		WHERE institution_id = $1 AND code = $2
		LIMIT 1;
	`

	var course models.Course

	err := r.db.QueryRow(query, institutionID, code).Scan(
		&course.Code,
		&course.InstitutionID,
		&course.Title,
		&course.Description,
		&course.CreditUnits,
		&course.DepartmentID,
		&course.Level,
		&course.Semester,
		&course.MaxCapacity,
		&course.CurrentEnrolled,
		&course.IsActive,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("course %s not found", code)
		}
		return nil, err
	}

	return &course, nil
}

// FindByCodes retrieves transcript course details in one tenant-scoped query.
func (r *PostgresCourseRepository) FindByCodes(institutionID int64, codes []string) ([]models.Course, error) {
	if len(codes) == 0 {
		return []models.Course{}, nil
	}

	rows, err := r.db.Query(`
		SELECT code, title, level
		FROM courses
		WHERE institution_id = $1 AND code = ANY($2)
		ORDER BY code`,
		institutionID,
		pq.Array(codes),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve courses by code: %w", err)
	}
	defer rows.Close()

	courses := make([]models.Course, 0, len(codes))
	for rows.Next() {
		var course models.Course
		if err := rows.Scan(&course.Code, &course.Title, &course.Level); err != nil {
			return nil, fmt.Errorf("scan course details: %w", err)
		}
		courses = append(courses, course)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate course details: %w", err)
	}
	return courses, nil
}

// GetAll returns every course.
func (r *PostgresCourseRepository) GetAll(institutionID int64) ([]models.Course, error) {
	query := `
		SELECT
			code,
			institution_id,
			title,
			description,
			credit_units,
			department_id,
			level,
			semester,
			max_capacity,
			current_enrolled,
			is_active
		FROM courses
		WHERE institution_id = $1
		ORDER BY code;
	`

	rows, err := r.db.Query(query, institutionID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve courses: %w", err)
	}
	defer rows.Close()

	var courses []models.Course

	for rows.Next() {
		var course models.Course

		if err := rows.Scan(
			&course.Code,
			&course.InstitutionID,
			&course.Title,
			&course.Description,
			&course.CreditUnits,
			&course.DepartmentID,
			&course.Level,
			&course.Semester,
			&course.MaxCapacity,
			&course.CurrentEnrolled,
			&course.IsActive,
		); err != nil {
			return nil, err
		}

		courses = append(courses, course)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return courses, nil
}

// GetByDepartment returns all courses belonging to a department.
func (r *PostgresCourseRepository) GetByDepartment(institutionID int64, departmentID int) ([]models.Course, error) {
	query := `
		SELECT
			code,
			institution_id,
			title,
			description,
			credit_units,
			department_id,
			level,
			semester,
			max_capacity,
			current_enrolled,
			is_active
		FROM courses
		WHERE institution_id = $1 AND department_id = $2
		ORDER BY code;
	`

	rows, err := r.db.Query(query, institutionID, departmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve department courses: %w", err)
	}
	defer rows.Close()

	var courses []models.Course

	for rows.Next() {
		var course models.Course

		if err := rows.Scan(
			&course.Code,
			&course.InstitutionID,
			&course.Title,
			&course.Description,
			&course.CreditUnits,
			&course.DepartmentID,
			&course.Level,
			&course.Semester,
			&course.MaxCapacity,
			&course.CurrentEnrolled,
			&course.IsActive,
		); err != nil {
			return nil, err
		}

		courses = append(courses, course)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return courses, nil
}

// Delete removes a course.
func (r *PostgresCourseRepository) Delete(institutionID int64, code string) error {
	query := `
		DELETE FROM courses
		WHERE institution_id = $1 AND code = $2;
	`

	result, err := r.db.Exec(query, institutionID, code)
	if err != nil {
		return fmt.Errorf("failed to delete course: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("course not found")
	}

	return nil
}

// Update modifies an existing course.
func (r *PostgresCourseRepository) Update(course *models.Course) error {
	query := `
		UPDATE courses
		SET
			title = $3,
			description = $4,
			credit_units = $5,
			department_id = $6,
			level = $7,
			semester = $8,
			max_capacity = $9,
			current_enrolled = $10,
			is_active = $11
		WHERE institution_id = $1 AND code = $2;
	`

	result, err := r.db.Exec(
		query,
		course.InstitutionID,
		course.Code,
		course.Title,
		course.Description,
		course.CreditUnits,
		course.DepartmentID,
		course.Level,
		course.Semester,
		course.MaxCapacity,
		course.CurrentEnrolled,
		course.IsActive,
	)
	if err != nil {
		return fmt.Errorf("failed to update course: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("course not found")
	}

	return nil
}
