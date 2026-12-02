package services

import (
	"errors"

	"campuscore/internal/models"
	"campuscore/internal/repository"
)

const MaxSemesterCredits = 24

type RegistrationService struct {
	students    models.UserRepository
	courses     models.CourseRepository
	enrollments models.EnrollmentRepository
}

// NewRegistrationService creates a registration service.
func NewRegistrationService(
	students models.UserRepository,
	courses models.CourseRepository,
	enrollments models.EnrollmentRepository,
) *RegistrationService {
	return &RegistrationService{
		students:    students,
		courses:     courses,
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

	// Verify student exists.
	_, err := s.students.FindByID(institutionID, studentID)
	if err != nil {
		return err
	}

	// Verify course exists.
	course, err := s.courses.FindByCode(institutionID, courseCode)
	if err != nil {
		return err
	}

	// Verify course is active.
	if !course.IsActive {
		return errors.New("course is not active")
	}

	// Check if the student has already registered this course.
	enrollments, err := s.enrollments.FindByStudent(institutionID, studentID)
	if err != nil {
		return err
	}

	for _, enrollment := range enrollments {
		if enrollment.CourseCode == courseCode &&
			enrollment.Session == session &&
			enrollment.Semester == semester {
			return errors.New("student is already registered for this course")
		}
	}

	// Verify course capacity.
	if course.CurrentEnrolled >= course.MaxCapacity {
		return errors.New("course has reached maximum capacity")
	}

	// Create the enrollment record.
	enrollment := &models.Enrollment{
		InstitutionID: institutionID,
		StudentID:   studentID,
		CourseCode:  courseCode,
		CreditUnits: course.CreditUnits,
		Session:     session,
		Semester:    semester,
		Status:      "approved",
	}

	if err := s.enrollments.Register(enrollment); err != nil {
		if errors.Is(err, repository.ErrDuplicateEnrollment) {
			return errors.New("student is already registered for this course")
		}

		return err
	}
	// Update course enrollment count.
	course.CurrentEnrolled++

	if err := s.courses.Update(course); err != nil {
		return err
	}

	return nil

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
	course, err := s.courses.FindByCode(institutionID, courseCode)
	if err != nil {
		return err
	}

	if err := s.enrollments.Delete(
		institutionID,
		studentID,
		courseCode,
		session,
		semester,
	); err != nil {
		return err
	}

	if course.CurrentEnrolled > 0 {
		course.CurrentEnrolled--
	}

	return s.courses.Update(course)
}
