package repository

import (
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestGetDashboardSummaryUsesSingleQuery(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	query := regexp.QuoteMeta(`
		SELECT
			(SELECT COUNT(*) FROM users
			 WHERE institution_id = $1 AND role = 'student'),
			(SELECT COUNT(*) FROM admission_applications
			 WHERE institution_id = $1),
			(SELECT COUNT(*) FROM departments
			 WHERE institution_id = $1),
			(SELECT COUNT(*) FROM courses
			 WHERE institution_id = $1),
			(SELECT COALESCE(AVG(gp), 0) FROM results
			 WHERE institution_id = $1 AND gp IS NOT NULL)
	`)
	mock.ExpectQuery(query).
		WithArgs(int64(27)).
		WillReturnRows(sqlmock.NewRows([]string{
			"total_students",
			"total_applicants",
			"total_departments",
			"total_courses",
			"average_cgpa",
		}).AddRow(250, 32, 8, 75, 3.42))

	summary, err := NewPostgresReportRepository(db).GetDashboardSummary(27)
	if err != nil {
		t.Fatalf("get dashboard summary: %v", err)
	}
	if summary.TotalStudents != 250 ||
		summary.TotalApplicants != 32 ||
		summary.TotalDepartments != 8 ||
		summary.TotalCourses != 75 ||
		summary.AverageCGPA != 3.42 {
		t.Fatalf("unexpected dashboard summary: %+v", summary)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}
