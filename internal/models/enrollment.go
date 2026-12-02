package models

import "time"

// Enrollment represents a student's registration for a course.
type Enrollment struct {
	ID          int       `json:"id" db:"id"`
	InstitutionID int64   `json:"-" db:"institution_id"`
	StudentID   string    `json:"student_id" db:"student_id"`
	CourseCode  string    `json:"course_code" db:"course_code"`
	CreditUnits int       `json:"credit_units" db:"credit_units"`
	SessionID   int       `json:"session_id" db:"session_id"`
	Session     string    `json:"session" db:"session"`
	Semester    string    `json:"semester" db:"semester"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// EnrollmentRepository defines the contract for student course enrollment operations.
type EnrollmentRepository interface {
	Register(enrollment *Enrollment) error
	FindByStudent(institutionID int64, studentID string) ([]Enrollment, error)
	FindByCourse(institutionID int64, courseCode string) ([]Enrollment, error)
	UpdateStatus(institutionID int64, studentID, courseCode, session, semester, status string) error
	Delete(institutionID int64, studentID, courseCode, session, semester string) error
}
