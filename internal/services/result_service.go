package services

import (
	"context"
	"errors"

	"campuscore/internal/models"
)

// ResultService contains result business logic.
type ResultService struct {
	repo models.ResultRepository
}

// NewResultService creates a new ResultService.
func NewResultService(
	repo models.ResultRepository,
) *ResultService {
	return &ResultService{
		repo: repo,
	}
}

// SubmitResult submits a student's result.
func (s *ResultService) SubmitResult(result *models.Result) error {
	if result == nil || result.InstitutionID <= 0 {
		return errors.New("institution-scoped result is required")
	}
	return s.repo.Submit(result)
}

// GetStudentResults returns all results belonging to a student.
func (s *ResultService) GetStudentResults(institutionID int64, studentID string) ([]models.Result, error) {
	return s.repo.FindByStudent(institutionID, studentID)
}

// GetCourseResults returns all results for a course.
func (s *ResultService) GetCourseResults(institutionID int64, courseCode string) ([]models.Result, error) {
	return s.repo.FindByCourse(institutionID, courseCode)
}

func (s *ResultService) GetStudentResultsPage(
	ctx context.Context,
	institutionID int64,
	studentID string,
	page models.PageRequest,
) (models.PageResult[models.Result], error) {
	return s.repo.FindByStudentPage(ctx, institutionID, studentID, page)
}

func (s *ResultService) GetCourseResultsPage(
	ctx context.Context,
	institutionID int64,
	courseCode string,
	page models.PageRequest,
) (models.PageResult[models.Result], error) {
	return s.repo.FindByCoursePage(ctx, institutionID, courseCode, page)
}

// UpdateResult updates an existing result.
func (s *ResultService) UpdateResult(result *models.Result) error {
	if result == nil || result.InstitutionID <= 0 {
		return errors.New("institution-scoped result is required")
	}
	return s.repo.Update(result)
}

// DeleteResult removes a result.
func (s *ResultService) DeleteResult(institutionID int64, id int) error {
	return s.repo.Delete(institutionID, id)
}
