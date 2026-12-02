package services

import (
	"errors"
	"strings"

	"campuscore/internal/models"
)

// UserService contains user business logic.
type UserService struct {
	repo models.UserRepository
}

// NewUserService creates a new UserService.
func NewUserService(
	repo models.UserRepository,
) *UserService {
	return &UserService{
		repo: repo,
	}
}

// GetProfile retrieves a user's profile.
func (s *UserService) GetProfile(
	institutionID int64,
	id string,
) (*models.User, error) {

	id = strings.TrimSpace(id)

	if id == "" {
		return nil, errors.New("user ID is required")
	}

	if institutionID <= 0 {
		return nil, errors.New("institution ID is required")
	}

	return s.repo.GetProfile(institutionID, id)
}

// UpdateProfile updates a user's profile.
func (s *UserService) UpdateProfile(
	user *models.User,
) error {

	if user == nil {
		return errors.New("user is required")
	}
	if user.InstitutionID <= 0 {
		return errors.New("institution ID is required")
	}

	user.ID = strings.TrimSpace(user.ID)

	if user.ID == "" {
		return errors.New("user ID is required")
	}

	return s.repo.UpdateProfile(user)
}
