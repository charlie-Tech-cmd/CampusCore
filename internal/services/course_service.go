package services

import "campuscore/internal/models"

// CourseService contains course business logic.
type CourseService struct {
	repo models.CourseRepository
}

// NewCourseService creates a CourseService.
func NewCourseService(
	repo models.CourseRepository,
) *CourseService {
	return &CourseService{
		repo: repo,
	}
}

// CreateCourse creates a new course.
func (s *CourseService) CreateCourse(course *models.Course) error {
	return s.repo.Create(course)
}

// GetCourse retrieves a course by code.
func (s *CourseService) GetCourse(institutionID int64, code string) (*models.Course, error) {
	return s.repo.FindByCode(institutionID, code)
}

// ListCourses retrieves every course.
func (s *CourseService) ListCourses(institutionID int64) ([]models.Course, error) {
	return s.repo.GetAll(institutionID)
}

// ListDepartmentCourses retrieves courses belonging to a department.
func (s *CourseService) ListDepartmentCourses(institutionID int64, departmentID int) ([]models.Course, error) {
	return s.repo.GetByDepartment(institutionID, departmentID)
}

// UpdateCourse updates a course.
func (s *CourseService) UpdateCourse(course *models.Course) error {
	return s.repo.Update(course)
}

// DeleteCourse removes a course.
func (s *CourseService) DeleteCourse(institutionID int64, code string) error {
	return s.repo.Delete(institutionID, code)
}
