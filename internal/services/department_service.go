package services

import (
	"campuscore/internal/models"
)

// DepartmentRepository defines the persistence contract.
type DepartmentRepository interface {
	Create(*models.Department) error
	FindByID(int64, int) (*models.Department, error)
	FindByCode(int64, string) (*models.Department, error)
	List(int64) ([]models.Department, error)
	Update(*models.Department) error
	Delete(int64, int) error
}

// DepartmentService contains department business logic.
type DepartmentService struct {
	repo DepartmentRepository
}

// NewDepartmentService creates a DepartmentService.
func NewDepartmentService(repo DepartmentRepository) *DepartmentService {
	return &DepartmentService{
		repo: repo,
	}
}

// CreateDepartment creates a department.
func (s *DepartmentService) CreateDepartment(department *models.Department) error {
	return s.repo.Create(department)
}

// GetDepartment retrieves a department by ID.
func (s *DepartmentService) GetDepartment(institutionID int64, id int) (*models.Department, error) {
	return s.repo.FindByID(institutionID, id)
}

// GetDepartmentByCode retrieves a department by code.
func (s *DepartmentService) GetDepartmentByCode(institutionID int64, code string) (*models.Department, error) {
	return s.repo.FindByCode(institutionID, code)
}

// ListDepartments retrieves all departments.
func (s *DepartmentService) ListDepartments(institutionID int64) ([]models.Department, error) {
	return s.repo.List(institutionID)
}

// UpdateDepartment updates a department.
func (s *DepartmentService) UpdateDepartment(department *models.Department) error {
	return s.repo.Update(department)
}

// DeleteDepartment removes a department.
func (s *DepartmentService) DeleteDepartment(institutionID int64, id int) error {
	return s.repo.Delete(institutionID, id)
}
