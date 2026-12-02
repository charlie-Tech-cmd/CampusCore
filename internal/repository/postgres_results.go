package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"campuscore/internal/models"
)

// PostgresResultRepository manages result persistence.
type PostgresResultRepository struct {
	db *sql.DB
}

// NewPostgresResultRepository creates a new result repository.
func NewPostgresResultRepository(db *sql.DB) *PostgresResultRepository {
	return &PostgresResultRepository{
		db: db,
	}
}

// Submit inserts a new academic result.
func (r *PostgresResultRepository) Submit(result *models.Result) error {
	query := `
		INSERT INTO results (
			institution_id,
			id,
			student_id,
			course_code,
			session,
			semester,
			score,
			grade,
			grade_point,
			credit_units,
			approved,
			approved_by
		)
		VALUES (
			$1,$2,$3,$4,$5,$6,
			$7,$8,$9,$10,$11,$12
		);
	`

	_, err := r.db.Exec(
		query,
		result.InstitutionID,
		result.ID,
		result.StudentID,
		result.CourseCode,
		result.Session,
		result.Semester,
		result.Score,
		result.Grade,
		result.GradePoint,
		result.CreditUnits,
		result.Approved,
		result.ApprovedBy,
	)

	if err != nil {
		return fmt.Errorf("failed to submit result: %w", err)
	}

	return nil
}

// FindByStudent returns all results belonging to a student.
func (r *PostgresResultRepository) FindByStudent(institutionID int64, studentID string) ([]models.Result, error) {
	query := `
		SELECT
			id,
			institution_id,
			student_id,
			course_code,
			session,
			semester,
			score,
			grade,
			grade_point,
			credit_units,
			approved,
			approved_by,
			created_at,
			updated_at
		FROM results
		WHERE institution_id = $1 AND student_id = $2
		ORDER BY session DESC, semester;
	`

	rows, err := r.db.Query(query, institutionID, studentID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve student results: %w", err)
	}
	defer rows.Close()

	var results []models.Result

	for rows.Next() {
		var result models.Result

		if err := rows.Scan(
			&result.ID,
			&result.InstitutionID,
			&result.StudentID,
			&result.CourseCode,
			&result.Session,
			&result.Semester,
			&result.Score,
			&result.Grade,
			&result.GradePoint,
			&result.CreditUnits,
			&result.Approved,
			&result.ApprovedBy,
			&result.CreatedAt,
			&result.UpdatedAt,
		); err != nil {
			return nil, err
		}

		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

// FindByCourse returns all results for a course.
func (r *PostgresResultRepository) FindByCourse(institutionID int64, courseCode string) ([]models.Result, error) {
	query := `
		SELECT
			id,
			institution_id,
			student_id,
			course_code,
			session,
			semester,
			score,
			grade,
			grade_point,
			credit_units,
			approved,
			approved_by,
			created_at,
			updated_at
		FROM results
		WHERE institution_id = $1 AND course_code = $2
		ORDER BY student_id;
	`

	rows, err := r.db.Query(query, institutionID, courseCode)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve course results: %w", err)
	}
	defer rows.Close()

	var results []models.Result

	for rows.Next() {
		var result models.Result

		if err := rows.Scan(
			&result.ID,
			&result.InstitutionID,
			&result.StudentID,
			&result.CourseCode,
			&result.Session,
			&result.Semester,
			&result.Score,
			&result.Grade,
			&result.GradePoint,
			&result.CreditUnits,
			&result.Approved,
			&result.ApprovedBy,
			&result.CreatedAt,
			&result.UpdatedAt,
		); err != nil {
			return nil, err
		}

		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func (r *PostgresResultRepository) FindByStudentPage(
	ctx context.Context,
	institutionID int64,
	studentID string,
	page models.PageRequest,
) (models.PageResult[models.Result], error) {
	return r.findPage(ctx, institutionID, "student_id", studentID, page)
}

func (r *PostgresResultRepository) FindByCoursePage(
	ctx context.Context,
	institutionID int64,
	courseCode string,
	page models.PageRequest,
) (models.PageResult[models.Result], error) {
	return r.findPage(ctx, institutionID, "course_code", courseCode, page)
}

func (r *PostgresResultRepository) GetStudentDashboardResults(
	ctx context.Context,
	institutionID int64,
	studentID string,
	limit int,
) (models.StudentDashboardResults, error) {
	if err := (models.PageRequest{Limit: limit}).Validate(); err != nil {
		return models.StudentDashboardResults{}, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT
			id,
			institution_id,
			student_id,
			course_code,
			session,
			semester,
			score,
			grade,
			grade_point,
			credit_units,
			approved,
			approved_by,
			created_at,
			updated_at,
			COALESCE(
				SUM(credit_units * grade_point) OVER ()
				/ NULLIF(SUM(credit_units) OVER (), 0),
				0
			) AS cgpa
		FROM results
		WHERE institution_id = $1 AND student_id = $2
		ORDER BY session DESC, semester, id DESC
		LIMIT $3`,
		institutionID,
		studentID,
		limit,
	)
	if err != nil {
		return models.StudentDashboardResults{}, fmt.Errorf("get student dashboard results: %w", err)
	}
	defer rows.Close()

	summary := models.StudentDashboardResults{Recent: make([]models.Result, 0, limit)}
	for rows.Next() {
		var result models.Result
		if err := rows.Scan(
			&result.ID,
			&result.InstitutionID,
			&result.StudentID,
			&result.CourseCode,
			&result.Session,
			&result.Semester,
			&result.Score,
			&result.Grade,
			&result.GradePoint,
			&result.CreditUnits,
			&result.Approved,
			&result.ApprovedBy,
			&result.CreatedAt,
			&result.UpdatedAt,
			&summary.CGPA,
		); err != nil {
			return models.StudentDashboardResults{}, fmt.Errorf("scan student dashboard results: %w", err)
		}
		summary.Recent = append(summary.Recent, result)
	}
	if err := rows.Err(); err != nil {
		return models.StudentDashboardResults{}, fmt.Errorf("iterate student dashboard results: %w", err)
	}
	return summary, nil
}

func (r *PostgresResultRepository) findPage(
	ctx context.Context,
	institutionID int64,
	filterColumn string,
	filterValue string,
	page models.PageRequest,
) (models.PageResult[models.Result], error) {
	if err := page.Validate(); err != nil {
		return models.PageResult[models.Result]{}, err
	}

	query := fmt.Sprintf(`
		SELECT
			id,
			institution_id,
			student_id,
			course_code,
			session,
			semester,
			score,
			grade,
			grade_point,
			credit_units,
			approved,
			approved_by,
			created_at,
			updated_at
		FROM results
		WHERE institution_id = $1 AND %s = $2
		ORDER BY session DESC, semester, id DESC
		LIMIT $3 OFFSET $4`,
		filterColumn,
	)
	rows, err := r.db.QueryContext(ctx, query, institutionID, filterValue, page.Limit+1, page.Offset)
	if err != nil {
		return models.PageResult[models.Result]{}, fmt.Errorf("list result page: %w", err)
	}
	defer rows.Close()

	results := make([]models.Result, 0, page.Limit+1)
	for rows.Next() {
		var result models.Result
		if err := rows.Scan(
			&result.ID,
			&result.InstitutionID,
			&result.StudentID,
			&result.CourseCode,
			&result.Session,
			&result.Semester,
			&result.Score,
			&result.Grade,
			&result.GradePoint,
			&result.CreditUnits,
			&result.Approved,
			&result.ApprovedBy,
			&result.CreatedAt,
			&result.UpdatedAt,
		); err != nil {
			return models.PageResult[models.Result]{}, fmt.Errorf("scan result page: %w", err)
		}
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return models.PageResult[models.Result]{}, fmt.Errorf("iterate result page: %w", err)
	}

	hasMore := len(results) > page.Limit
	if hasMore {
		results = results[:page.Limit]
	}
	return models.PageResult[models.Result]{
		Items: results, Limit: page.Limit, Offset: page.Offset, HasMore: hasMore,
	}, nil
}

// Update modifies an existing result.
func (r *PostgresResultRepository) Update(result *models.Result) error {
	query := `
		UPDATE results
		SET
			score = $3,
			grade = $4,
			grade_point = $5,
			credit_units = $6,
			approved = $7,
			approved_by = $8
		WHERE institution_id = $1 AND id = $2;
	`

	res, err := r.db.Exec(
		query,
		result.InstitutionID,
		result.ID,
		result.Score,
		result.Grade,
		result.GradePoint,
		result.CreditUnits,
		result.Approved,
		result.ApprovedBy,
	)

	if err != nil {
		return fmt.Errorf("failed to update result: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("result not found")
	}

	return nil
}

// Delete removes a result.
func (r *PostgresResultRepository) Delete(institutionID int64, id int) error {
	query := `
		DELETE FROM results
		WHERE institution_id = $1 AND id = $2;
	`

	res, err := r.db.Exec(query, institutionID, id)
	if err != nil {
		return fmt.Errorf("failed to delete result: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("result not found")
	}

	return nil
}
