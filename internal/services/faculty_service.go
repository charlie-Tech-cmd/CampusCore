package services

import (
	"campuscore/internal/models"
)

// FacultyService contains faculty business logic.
type FacultyService struct {
	repo models.FacultyRepository
}

// NewFacultyService creates a FacultyService.
func NewFacultyService(
	repo models.FacultyRepository,
) *FacultyService {
	return &FacultyService{
		repo: repo,
	}
}

// CreateFaculty creates a faculty.
func (s *FacultyService) CreateFaculty(faculty *models.Faculty) error {
	return s.repo.Create(faculty)
}

// GetFaculty retrieves a faculty by ID.
func (s *FacultyService) GetFaculty(institutionID int64, id int) (*models.Faculty, error) {
	return s.repo.FindByID(institutionID, id)
}

// GetFacultyByCode retrieves a faculty by code.
func (s *FacultyService) GetFacultyByCode(institutionID int64, code string) (*models.Faculty, error) {
	return s.repo.FindByCode(institutionID, code)
}

// ListFaculties retrieves all faculties.
func (s *FacultyService) ListFaculties(institutionID int64) ([]models.Faculty, error) {
	return s.repo.List(institutionID)
}

// UpdateFaculty updates a faculty.
func (s *FacultyService) UpdateFaculty(faculty *models.Faculty) error {
	return s.repo.Update(faculty)
}

// DeleteFaculty removes a faculty.
func (s *FacultyService) DeleteFaculty(institutionID int64, id int) error {
	return s.repo.Delete(institutionID, id)
}
