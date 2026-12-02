package services

import (
	"context"
	"errors"
	"time"

	"campuscore/internal/models"
)

// AttendanceService contains attendance business logic.
type AttendanceService struct {
	attendance models.AttendanceRepository
}

// NewAttendanceService creates a new AttendanceService.
func NewAttendanceService(
	attendance models.AttendanceRepository,
) *AttendanceService {
	return &AttendanceService{
		attendance: attendance,
	}
}

// MarkAttendance records attendance for a student.
func (s *AttendanceService) MarkAttendance(
	record *models.Attendance,
) error {
	if record == nil || record.InstitutionID <= 0 {
		return errors.New("institution-scoped attendance record is required")
	}

	// Validate attendance status.
	switch record.Status {
	case "present", "absent", "excused":
		// valid
	default:
		return errors.New("invalid attendance status")
	}

	// Automatically timestamp when attendance is marked.
	record.MarkedAt = time.Now()

	// Persist the attendance record.
	if err := s.attendance.Create(record); err != nil {
		return err
	}

	return nil
}

// GetAttendance retrieves an attendance record by ID.
func (s *AttendanceService) GetAttendance(
	institutionID int64,
	id int,
) (*models.Attendance, error) {

	return s.attendance.FindByID(institutionID, id)
}

// ListAttendance returns all attendance records.
func (s *AttendanceService) ListAttendance(institutionID int64) ([]models.Attendance, error) {
	return s.attendance.GetAll(institutionID)
}

// ListStudentAttendance returns attendance for one student.
func (s *AttendanceService) ListStudentAttendance(
	institutionID int64,
	studentID string,
) ([]models.Attendance, error) {

	return s.attendance.GetByStudent(institutionID, studentID)
}

// ListCourseAttendance returns attendance for one course.
func (s *AttendanceService) ListCourseAttendance(
	institutionID int64,
	courseCode string,
) ([]models.Attendance, error) {

	return s.attendance.GetByCourse(institutionID, courseCode)
}

// ListLecturerAttendance returns attendance recorded by a lecturer.
func (s *AttendanceService) ListLecturerAttendance(
	institutionID int64,
	lecturerID string,
) ([]models.Attendance, error) {

	return s.attendance.GetByLecturer(institutionID, lecturerID)
}

func (s *AttendanceService) ListAttendancePage(
	ctx context.Context,
	institutionID int64,
	page models.PageRequest,
) (models.PageResult[models.Attendance], error) {
	return s.attendance.ListAllPage(ctx, institutionID, page)
}

func (s *AttendanceService) ListStudentAttendancePage(
	ctx context.Context,
	institutionID int64,
	studentID string,
	page models.PageRequest,
) (models.PageResult[models.Attendance], error) {
	return s.attendance.ListByStudentPage(ctx, institutionID, studentID, page)
}

func (s *AttendanceService) ListCourseAttendancePage(
	ctx context.Context,
	institutionID int64,
	courseCode string,
	page models.PageRequest,
) (models.PageResult[models.Attendance], error) {
	return s.attendance.ListByCoursePage(ctx, institutionID, courseCode, page)
}

func (s *AttendanceService) ListLecturerAttendancePage(
	ctx context.Context,
	institutionID int64,
	lecturerID string,
	page models.PageRequest,
) (models.PageResult[models.Attendance], error) {
	return s.attendance.ListByLecturerPage(ctx, institutionID, lecturerID, page)
}

// UpdateAttendance updates an attendance record.
func (s *AttendanceService) UpdateAttendance(
	record *models.Attendance,
) error {
	if record == nil || record.InstitutionID <= 0 {
		return errors.New("institution-scoped attendance record is required")
	}

	// Validate attendance status.
	switch record.Status {
	case "present", "absent", "excused":
		// valid
	default:
		return errors.New("invalid attendance status")
	}

	return s.attendance.Update(record)
}

// DeleteAttendance removes an attendance record.
func (s *AttendanceService) DeleteAttendance(
	institutionID int64,
	id int,
) error {

	return s.attendance.Delete(institutionID, id)
}
