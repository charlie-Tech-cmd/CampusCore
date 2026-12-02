package repository

import (
	"database/sql"

	"campuscore/internal/models"
)

type PostgresReportRepository struct {
	db *sql.DB
}

func NewPostgresReportRepository(
	db *sql.DB,
) *PostgresReportRepository {

	return &PostgresReportRepository{
		db: db,
	}
}

func (r *PostgresReportRepository) GetDashboardSummary(institutionID int64) (
	*models.DashboardSummary,
	error,
) {

	summary := &models.DashboardSummary{}

	err := r.db.QueryRow(`
		SELECT COUNT(*)
		FROM users
		WHERE institution_id = $1 AND role = 'student'
	`, institutionID).Scan(&summary.TotalStudents)

	if err != nil {
		return nil, err
	}

	err = r.db.QueryRow(`
	SELECT COUNT(*)
	FROM admission_applications
	WHERE institution_id = $1
`, institutionID).Scan(&summary.TotalApplicants)

	if err != nil {
		return nil, err
	}

	err = r.db.QueryRow(`
	SELECT COUNT(*)
	FROM departments
	WHERE institution_id = $1
`, institutionID).Scan(&summary.TotalDepartments)

	if err != nil {
		return nil, err
	}

	err = r.db.QueryRow(`
	SELECT COUNT(*)
	FROM courses
	WHERE institution_id = $1
`, institutionID).Scan(&summary.TotalCourses)

	if err != nil {
		return nil, err
	}

	err = r.db.QueryRow(`
	SELECT COALESCE(AVG(gp), 0)
	FROM results
	WHERE institution_id = $1 AND gp IS NOT NULL
`, institutionID).Scan(&summary.AverageCGPA)

	if err != nil {
		return nil, err
	}
	return summary, nil

}

func (r *PostgresReportRepository) GetAdmissionReport(institutionID int64) (
	*models.AdmissionReport,
	error,
) {

	return &models.AdmissionReport{}, nil
}
