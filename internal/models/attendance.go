package models

import (
	"context"
	"time"
)

// Attendance represents a student's attendance for a scheduled class.
type Attendance struct {
	ID            int       `json:"id" db:"id"`
	InstitutionID int64     `json:"-" db:"institution_id"`
	StudentID     string    `json:"student_id" db:"student_id"`
	CourseCode    string    `json:"course_code" db:"course_code"`
	LecturerID    string    `json:"lecturer_id" db:"lecturer_id"`
	Session       string    `json:"session" db:"session"`
	Semester      string    `json:"semester" db:"semester"`
	ClassDate     time.Time `json:"class_date" db:"class_date"`
	Status        string    `json:"status" db:"status"` // present, absent, excused
	MarkedAt      time.Time `json:"marked_at" db:"marked_at"`
}

// AttendanceRepository defines attendance persistence operations.
type AttendanceRepository interface {
	Create(record *Attendance) error
	FindByID(institutionID int64, id int) (*Attendance, error)
	GetAll(institutionID int64) ([]Attendance, error)
	GetByStudent(institutionID int64, studentID string) ([]Attendance, error)
	GetByCourse(institutionID int64, courseCode string) ([]Attendance, error)
	GetByLecturer(institutionID int64, lecturerID string) ([]Attendance, error)
	ListAllPage(ctx context.Context, institutionID int64, page PageRequest) (PageResult[Attendance], error)
	ListByStudentPage(ctx context.Context, institutionID int64, studentID string, page PageRequest) (PageResult[Attendance], error)
	ListByCoursePage(ctx context.Context, institutionID int64, courseCode string, page PageRequest) (PageResult[Attendance], error)
	ListByLecturerPage(ctx context.Context, institutionID int64, lecturerID string, page PageRequest) (PageResult[Attendance], error)
	Update(record *Attendance) error
	Delete(institutionID int64, id int) error
}
