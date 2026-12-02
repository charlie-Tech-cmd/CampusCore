package models

import (
	"context"
	"time"
)

// Result represents a student's academic performance in a course.
type Result struct {
	ID            int       `json:"id" db:"id"`
	InstitutionID int64     `json:"-" db:"institution_id"`
	StudentID     string    `json:"student_id" db:"student_id"`
	CourseCode    string    `json:"course_code" db:"course_code"`
	Session       string    `json:"session" db:"session"`
	Semester      string    `json:"semester" db:"semester"`
	Score         float64   `json:"score" db:"score"`
	Grade         string    `json:"grade" db:"grade"`
	GradePoint    float64   `json:"grade_point" db:"grade_point"`
	CreditUnits   int       `json:"credit_units" db:"credit_units"`
	Approved      bool      `json:"approved" db:"approved"`
	ApprovedBy    string    `json:"approved_by,omitempty" db:"approved_by"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// ResultRepository defines the contract for academic result operations.
type ResultRepository interface {
	Submit(result *Result) error
	FindByStudent(institutionID int64, studentID string) ([]Result, error)
	FindByCourse(institutionID int64, courseCode string) ([]Result, error)
	FindByStudentPage(ctx context.Context, institutionID int64, studentID string, page PageRequest) (PageResult[Result], error)
	FindByCoursePage(ctx context.Context, institutionID int64, courseCode string, page PageRequest) (PageResult[Result], error)
	GetStudentDashboardResults(ctx context.Context, institutionID int64, studentID string, limit int) (StudentDashboardResults, error)
	Update(result *Result) error
	Delete(institutionID int64, id int) error
}
