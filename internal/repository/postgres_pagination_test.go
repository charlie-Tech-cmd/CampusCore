package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	"campuscore/internal/models"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestAttendanceStudentPageIsBoundedAndTenantScoped(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT")+`[\s\S]+FROM attendance\s+WHERE institution_id = \$1 AND student_id = \$2\s+ORDER BY class_date DESC, id DESC\s+LIMIT \$3 OFFSET \$4`).
		WithArgs(int64(27), "STU027", 3, 4).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "institution_id", "student_id", "course_code", "lecturer_id",
			"session", "semester", "class_date", "status", "marked_at",
		}).
			AddRow(9, 27, "STU027", "CS101", "LEC1", "2025/2026", "First", now, "present", now).
			AddRow(8, 27, "STU027", "CS102", "LEC1", "2025/2026", "First", now, "absent", now).
			AddRow(7, 27, "STU027", "CS103", "LEC1", "2025/2026", "First", now, "present", now))

	page, err := NewPostgresAttendanceRepository(db).ListByStudentPage(
		context.Background(),
		27,
		"STU027",
		models.PageRequest{Limit: 2, Offset: 4},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || !page.HasMore || page.Offset != 4 || page.Limit != 2 {
		t.Fatalf("unexpected attendance page: %+v", page)
	}
	if page.Items[0].ID != 9 || page.Items[1].ID != 8 {
		t.Fatalf("unexpected page records: %+v", page.Items)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestStudentResultPageUsesBoundedTenantQuery(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()
	mock.ExpectQuery(`FROM results\s+WHERE institution_id = \$1 AND student_id = \$2\s+ORDER BY session DESC, semester, id DESC\s+LIMIT \$3 OFFSET \$4`).
		WithArgs(int64(11), "STU011", 3, 0).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "institution_id", "student_id", "course_code", "session", "semester",
			"score", "grade", "grade_point", "credit_units", "approved", "approved_by",
			"created_at", "updated_at",
		}).
			AddRow(3, 11, "STU011", "CS101", "2025/2026", "First", 86.0, "A", 5.0, 3, true, "ADM1", now, now).
			AddRow(2, 11, "STU011", "CS102", "2025/2026", "First", 76.0, "B", 4.0, 3, true, "ADM1", now, now).
			AddRow(1, 11, "STU011", "CS103", "2025/2026", "First", 66.0, "C", 3.0, 3, true, "ADM1", now, now))

	page, err := NewPostgresResultRepository(db).FindByStudentPage(
		context.Background(),
		11,
		"STU011",
		models.PageRequest{Limit: 2},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || !page.HasMore || page.Items[0].ID != 3 {
		t.Fatalf("unexpected results page: %+v", page)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestNotificationPageUsesBoundedTenantQuery(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()
	mock.ExpectQuery(`FROM notifications\s+WHERE institution_id = \$1 AND user_id = \$2\s+ORDER BY created_at DESC, id DESC\s+LIMIT \$3 OFFSET \$4`).
		WithArgs(int64(13), "STU013", 3, 0).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "institution_id", "user_id", "title", "message", "type", "is_read", "created_at",
		}).
			AddRow(3, 13, "STU013", "New result", "Result is ready", "result", false, now).
			AddRow(2, 13, "STU013", "Fees due", "Fee reminder", "fee_reminder", true, now).
			AddRow(1, 13, "STU013", "Update", "Campus update", "announcement", true, now))

	page, err := NewPostgresNotificationRepository(db).FindByUserPage(
		context.Background(),
		13,
		"STU013",
		models.PageRequest{Limit: 2},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || !page.HasMore || page.Items[0].ID != 3 {
		t.Fatalf("unexpected notification page: %+v", page)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestStudentDashboardResultsAreRecentAndRetainFullHistoryCGPA(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()
	mock.ExpectQuery(`FROM results\s+WHERE institution_id = \$1 AND student_id = \$2\s+ORDER BY session DESC, semester, id DESC\s+LIMIT \$3`).
		WithArgs(int64(11), "STU011", 5).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "institution_id", "student_id", "course_code", "session", "semester",
			"score", "grade", "grade_point", "credit_units", "approved", "approved_by",
			"created_at", "updated_at", "cgpa",
		}).AddRow(3, 11, "STU011", "CS101", "2025/2026", "First",
			86.0, "A", 5.0, 3, true, "ADM1", now, now, 3.72))

	summary, err := NewPostgresResultRepository(db).GetStudentDashboardResults(
		context.Background(),
		11,
		"STU011",
		5,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(summary.Recent) != 1 || summary.Recent[0].ID != 3 || summary.CGPA != 3.72 {
		t.Fatalf("unexpected student dashboard result summary: %+v", summary)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestStudentDashboardNotificationsAreBoundedAndCountAllUnread(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()
	mock.ExpectQuery(`COUNT\(\*\) FILTER \(WHERE NOT is_read\) OVER \(\) AS unread_count\s+FROM notifications\s+WHERE institution_id = \$1 AND user_id = \$2\s+ORDER BY created_at DESC, id DESC\s+LIMIT \$3`).
		WithArgs(int64(13), "STU013", 5).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "institution_id", "user_id", "title", "message", "type", "is_read", "created_at", "unread_count",
		}).AddRow(3, 13, "STU013", "New result", "Result is ready", "result", false, now, 4))

	summary, err := NewPostgresNotificationRepository(db).GetStudentDashboardNotifications(
		context.Background(),
		13,
		"STU013",
		5,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(summary.Recent) != 1 || summary.Recent[0].ID != 3 || summary.UnreadCount != 4 {
		t.Fatalf("unexpected student dashboard notification summary: %+v", summary)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
