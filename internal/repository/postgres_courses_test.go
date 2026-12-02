package repository

import (
	"reflect"
	"testing"

	"campuscore/internal/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
)

func TestFindByCodesUsesOneTenantScopedQuery(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresCourseRepository(db)
	mock.ExpectQuery(`SELECT code, title, level\s+FROM courses\s+WHERE institution_id = \$1 AND code = ANY\(\$2\)\s+ORDER BY code`).
		WithArgs(int64(27), pq.Array([]string{"CS101", "CS102"})).
		WillReturnRows(sqlmock.NewRows([]string{"code", "title", "level"}).
			AddRow("CS101", "Introduction to Computing", 100).
			AddRow("CS102", "Discrete Mathematics", 100))

	courses, err := repo.FindByCodes(27, []string{"CS101", "CS102"})
	if err != nil {
		t.Fatalf("find courses by codes: %v", err)
	}
	if len(courses) != 2 ||
		courses[0] != (models.Course{Code: "CS101", Title: "Introduction to Computing", Level: 100}) ||
		courses[1] != (models.Course{Code: "CS102", Title: "Discrete Mathematics", Level: 100}) {
		t.Fatalf("unexpected course results: %+v", courses)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestFindByCodesEmptyInputDoesNotQueryDatabase(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresCourseRepository(db)
	courses, err := repo.FindByCodes(27, nil)
	if err != nil {
		t.Fatalf("find courses by empty codes: %v", err)
	}
	if !reflect.DeepEqual(courses, []models.Course{}) {
		t.Fatalf("expected empty course slice, got %#v", courses)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected database query: %v", err)
	}
}
