package services

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"campuscore/internal/models"
)

type batchCourseRepositoryStub struct {
	calls   int
	codes   []string
	courses []models.Course
	err     error
}

func (r *batchCourseRepositoryStub) FindByCodes(_ int64, codes []string) ([]models.Course, error) {
	r.calls++
	r.codes = append([]string(nil), codes...)
	return r.courses, r.err
}

func TestBuildSemesterTranscriptsBatchesUniqueCourseLookups(t *testing.T) {
	courses := &batchCourseRepositoryStub{
		courses: []models.Course{
			{Code: "CS101", Title: "Introduction to Computing", Level: 100},
			{Code: "CS102", Title: "Discrete Mathematics", Level: 100},
		},
	}
	service := &TranscriptService{courses: courses}
	results := []models.Result{
		{CourseCode: "CS101", Session: "2024/2025", Semester: "First", GradePoint: 4, CreditUnits: 3},
		{CourseCode: "CS102", Session: "2024/2025", Semester: "First", GradePoint: 3, CreditUnits: 2},
		{CourseCode: "CS101", Session: "2024/2025", Semester: "Second", GradePoint: 5, CreditUnits: 3},
	}

	semesters, err := service.buildSemesterTranscripts(9, results)
	if err != nil {
		t.Fatalf("build semester transcripts: %v", err)
	}
	if courses.calls != 1 {
		t.Fatalf("expected one batch lookup, got %d", courses.calls)
	}
	if !reflect.DeepEqual(courses.codes, []string{"CS101", "CS102"}) {
		t.Fatalf("unexpected batch course codes: %v", courses.codes)
	}
	if len(semesters) != 2 || len(semesters[0].Courses) != 2 || len(semesters[1].Courses) != 1 {
		t.Fatalf("unexpected semester grouping: %+v", semesters)
	}
	if semesters[0].Courses[0].CourseTitle != "Introduction to Computing" {
		t.Fatalf("course details were not applied: %+v", semesters[0].Courses[0])
	}
}

func TestBuildSemesterTranscriptsReportsMissingCourse(t *testing.T) {
	service := &TranscriptService{
		courses: &batchCourseRepositoryStub{},
	}

	_, err := service.buildSemesterTranscripts(9, []models.Result{
		{CourseCode: "CS404"},
	})
	if err == nil || !strings.Contains(err.Error(), "CS404") {
		t.Fatalf("expected missing course error, got %v", err)
	}
}

func TestBuildSemesterTranscriptsReportsBatchLookupFailure(t *testing.T) {
	expectedErr := errors.New("database unavailable")
	service := &TranscriptService{
		courses: &batchCourseRepositoryStub{err: expectedErr},
	}

	_, err := service.buildSemesterTranscripts(9, []models.Result{
		{CourseCode: "CS101"},
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected wrapped database error, got %v", err)
	}
}
