package services

import (
	"campuscore/internal/models"
)

type RegistrationService struct {
	academic    *AcademicService
	enrollments models.EnrollmentRepository
}

// NewRegistrationService creates a registration service.
func NewRegistrationService(
	academic *AcademicService,
	enrollments models.EnrollmentRepository,
) *RegistrationService {
	return &RegistrationService{
		academic:    academic,
		enrollments: enrollments,
	}
}

// RegisterCourse registers a student for a course.
func (s *RegistrationService) RegisterCourse(
	institutionID int64,
	studentID string,
	courseCode string,
	session string,
	semester string,
) error {
	return s.academic.RegisterCourse(institutionID, studentID, courseCode, session, semester)
}

func (s *RegistrationService) GetStudentCourses(
	institutionID int64,
	studentID string,
) ([]models.Enrollment, error) {

	return s.enrollments.FindByStudent(institutionID, studentID)
}

func (s *RegistrationService) DropCourse(
	institutionID int64,
	studentID string,
	courseCode string,
	session string,
	semester string,
) error {
	return s.academic.DropCourse(institutionID, studentID, courseCode, session, semester)
}
