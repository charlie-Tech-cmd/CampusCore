package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"campuscore/internal/models"
)

type PostgresAttendanceRepository struct {
	db *sql.DB
}

func NewPostgresAttendanceRepository(db *sql.DB) *PostgresAttendanceRepository {
	return &PostgresAttendanceRepository{
		db: db,
	}
}

// Create stores a new attendance record.
func (r *PostgresAttendanceRepository) Create(
	record *models.Attendance,
) error {

	query := `
		INSERT INTO attendance (
			institution_id,
			student_id,
			course_code,
			lecturer_id,
			session,
			semester,
			class_date,
			status,
			marked_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9);
	`

	_, err := r.db.Exec(
		query,
		record.InstitutionID,
		record.StudentID,
		record.CourseCode,
		record.LecturerID,
		record.Session,
		record.Semester,
		record.ClassDate,
		record.Status,
		record.MarkedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create attendance: %w", err)
	}

	return nil
}

// FindByID returns an attendance record by ID.
func (r *PostgresAttendanceRepository) FindByID(
	institutionID int64,
	id int,
) (*models.Attendance, error) {

	query := `
		SELECT
			id,
			institution_id,
			student_id,
			course_code,
			lecturer_id,
			session,
			semester,
			class_date,
			status,
			marked_at
		FROM attendance
		WHERE institution_id = $1 AND id = $2
		LIMIT 1;
	`

	var record models.Attendance

	err := r.db.QueryRow(query, institutionID, id).Scan(
		&record.ID,
		&record.InstitutionID,
		&record.StudentID,
		&record.CourseCode,
		&record.LecturerID,
		&record.Session,
		&record.Semester,
		&record.ClassDate,
		&record.Status,
		&record.MarkedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("attendance record not found")
		}
		return nil, err
	}

	return &record, nil
}

// GetAll returns all attendance records.
func (r *PostgresAttendanceRepository) GetAll(institutionID int64) ([]models.Attendance, error) {
	query := `
		SELECT
			id,
			institution_id,
			student_id,
			course_code,
			lecturer_id,
			session,
			semester,
			class_date,
			status,
			marked_at
		FROM attendance
		WHERE institution_id = $1
		ORDER BY class_date DESC;
	`

	rows, err := r.db.Query(query, institutionID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve attendance records: %w", err)
	}
	defer rows.Close()

	var records []models.Attendance

	for rows.Next() {
		var record models.Attendance

		if err := rows.Scan(
			&record.ID,
			&record.InstitutionID,
			&record.StudentID,
			&record.CourseCode,
			&record.LecturerID,
			&record.Session,
			&record.Semester,
			&record.ClassDate,
			&record.Status,
			&record.MarkedAt,
		); err != nil {
			return nil, err
		}

		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return records, nil
}

// GetByStudent returns attendance records for a student.
func (r *PostgresAttendanceRepository) GetByStudent(
	institutionID int64,
	studentID string,
) ([]models.Attendance, error) {

	query := `
		SELECT
			id,
			institution_id,
			student_id,
			course_code,
			lecturer_id,
			session,
			semester,
			class_date,
			status,
			marked_at
		FROM attendance
		WHERE institution_id = $1 AND student_id = $2
		ORDER BY class_date DESC;
	`

	rows, err := r.db.Query(query, institutionID, studentID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve student attendance: %w", err)
	}
	defer rows.Close()

	var records []models.Attendance

	for rows.Next() {
		var record models.Attendance

		if err := rows.Scan(
			&record.ID,
			&record.InstitutionID,
			&record.StudentID,
			&record.CourseCode,
			&record.LecturerID,
			&record.Session,
			&record.Semester,
			&record.ClassDate,
			&record.Status,
			&record.MarkedAt,
		); err != nil {
			return nil, err
		}

		records = append(records, record)
	}

	return records, rows.Err()
}

// GetByCourse returns attendance records for a course.
func (r *PostgresAttendanceRepository) GetByCourse(
	institutionID int64,
	courseCode string,
) ([]models.Attendance, error) {

	query := `
		SELECT
			id,
			institution_id,
			student_id,
			course_code,
			lecturer_id,
			session,
			semester,
			class_date,
			status,
			marked_at
		FROM attendance
		WHERE institution_id = $1 AND course_code = $2
		ORDER BY class_date DESC;
	`

	rows, err := r.db.Query(query, institutionID, courseCode)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve course attendance: %w", err)
	}
	defer rows.Close()

	var records []models.Attendance

	for rows.Next() {
		var record models.Attendance

		if err := rows.Scan(
			&record.ID,
			&record.InstitutionID,
			&record.StudentID,
			&record.CourseCode,
			&record.LecturerID,
			&record.Session,
			&record.Semester,
			&record.ClassDate,
			&record.Status,
			&record.MarkedAt,
		); err != nil {
			return nil, err
		}

		records = append(records, record)
	}

	return records, rows.Err()
}

// GetByLecturer returns attendance records marked by a lecturer.
func (r *PostgresAttendanceRepository) GetByLecturer(
	institutionID int64,
	lecturerID string,
) ([]models.Attendance, error) {

	query := `
		SELECT
			id,
			institution_id,
			student_id,
			course_code,
			lecturer_id,
			session,
			semester,
			class_date,
			status,
			marked_at
		FROM attendance
		WHERE institution_id = $1 AND lecturer_id = $2
		ORDER BY class_date DESC;
	`

	rows, err := r.db.Query(query, institutionID, lecturerID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve lecturer attendance: %w", err)
	}
	defer rows.Close()

	var records []models.Attendance

	for rows.Next() {
		var record models.Attendance

		if err := rows.Scan(
			&record.ID,
			&record.InstitutionID,
			&record.StudentID,
			&record.CourseCode,
			&record.LecturerID,
			&record.Session,
			&record.Semester,
			&record.ClassDate,
			&record.Status,
			&record.MarkedAt,
		); err != nil {
			return nil, err
		}

		records = append(records, record)
	}

	return records, rows.Err()
}

func (r *PostgresAttendanceRepository) ListAllPage(
	ctx context.Context,
	institutionID int64,
	page models.PageRequest,
) (models.PageResult[models.Attendance], error) {
	return r.listPage(ctx, institutionID, "", nil, page)
}

func (r *PostgresAttendanceRepository) ListByStudentPage(
	ctx context.Context,
	institutionID int64,
	studentID string,
	page models.PageRequest,
) (models.PageResult[models.Attendance], error) {
	return r.listPage(ctx, institutionID, " AND student_id = $2", studentID, page)
}

func (r *PostgresAttendanceRepository) ListByCoursePage(
	ctx context.Context,
	institutionID int64,
	courseCode string,
	page models.PageRequest,
) (models.PageResult[models.Attendance], error) {
	return r.listPage(ctx, institutionID, " AND course_code = $2", courseCode, page)
}

func (r *PostgresAttendanceRepository) ListByLecturerPage(
	ctx context.Context,
	institutionID int64,
	lecturerID string,
	page models.PageRequest,
) (models.PageResult[models.Attendance], error) {
	return r.listPage(ctx, institutionID, " AND lecturer_id = $2", lecturerID, page)
}

func (r *PostgresAttendanceRepository) listPage(
	ctx context.Context,
	institutionID int64,
	filter string,
	filterValue any,
	page models.PageRequest,
) (models.PageResult[models.Attendance], error) {
	if err := page.Validate(); err != nil {
		return models.PageResult[models.Attendance]{}, err
	}

	args := []any{institutionID}
	if filter != "" {
		args = append(args, filterValue)
	}
	limitPosition := len(args) + 1
	offsetPosition := len(args) + 2
	args = append(args, page.Limit+1, page.Offset)

	query := fmt.Sprintf(`
		SELECT
			id,
			institution_id,
			student_id,
			course_code,
			lecturer_id,
			session,
			semester,
			class_date,
			status,
			marked_at
		FROM attendance
		WHERE institution_id = $1%s
		ORDER BY class_date DESC, id DESC
		LIMIT $%d OFFSET $%d`,
		filter,
		limitPosition,
		offsetPosition,
	)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return models.PageResult[models.Attendance]{}, fmt.Errorf("list attendance page: %w", err)
	}
	defer rows.Close()

	records := make([]models.Attendance, 0, page.Limit+1)
	for rows.Next() {
		var record models.Attendance
		if err := rows.Scan(
			&record.ID,
			&record.InstitutionID,
			&record.StudentID,
			&record.CourseCode,
			&record.LecturerID,
			&record.Session,
			&record.Semester,
			&record.ClassDate,
			&record.Status,
			&record.MarkedAt,
		); err != nil {
			return models.PageResult[models.Attendance]{}, fmt.Errorf("scan attendance page: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return models.PageResult[models.Attendance]{}, fmt.Errorf("iterate attendance page: %w", err)
	}

	hasMore := len(records) > page.Limit
	if hasMore {
		records = records[:page.Limit]
	}
	return models.PageResult[models.Attendance]{
		Items: records, Limit: page.Limit, Offset: page.Offset, HasMore: hasMore,
	}, nil
}

// Delete removes an attendance record.
func (r *PostgresAttendanceRepository) Delete(institutionID int64, id int) error {

	query := `
		DELETE FROM attendance
		WHERE institution_id = $1 AND id = $2;
	`

	result, err := r.db.Exec(query, institutionID, id)
	if err != nil {
		return fmt.Errorf("failed to delete attendance record: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("attendance record not found")
	}

	return nil
}

// Update modifies an attendance record.
func (r *PostgresAttendanceRepository) Update(
	record *models.Attendance,
) error {

	query := `
		UPDATE attendance
		SET
			student_id = $3,
			course_code = $4,
			lecturer_id = $5,
			session = $6,
			semester = $7,
			class_date = $8,
			status = $9,
			marked_at = $10
		WHERE institution_id = $1 AND id = $2;
	`

	result, err := r.db.Exec(
		query,
		record.InstitutionID,
		record.ID,
		record.StudentID,
		record.CourseCode,
		record.LecturerID,
		record.Session,
		record.Semester,
		record.ClassDate,
		record.Status,
		record.MarkedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update attendance: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("attendance record not found")
	}

	return nil
}
