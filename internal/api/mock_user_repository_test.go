package api

import "campuscore/internal/models"

type mockUserRepository struct {
	createFunc          func(*models.User) error
	findByIDFunc        func(int64, string) (*models.User, error)
	findByEmailFunc     func(int64, string) (*models.User, error)
	updateLastLoginFunc func(int64, string) error

	getProfileFunc    func(int64, string) (*models.User, error)
	updateProfileFunc func(*models.User) error
}

func (m *mockUserRepository) Create(user *models.User) error {
	if m.createFunc != nil {
		return m.createFunc(user)
	}
	return nil
}

func (m *mockUserRepository) FindByID(institutionID int64, id string) (*models.User, error) {
	if m.findByIDFunc != nil {
		return m.findByIDFunc(institutionID, id)
	}
	return nil, nil
}

func (m *mockUserRepository) FindByEmail(institutionID int64, email string) (*models.User, error) {
	if m.findByEmailFunc != nil {
		return m.findByEmailFunc(institutionID, email)
	}
	return nil, nil
}

func (m *mockUserRepository) UpdateLastLogin(institutionID int64, id string) error {
	if m.updateLastLoginFunc != nil {
		return m.updateLastLoginFunc(institutionID, id)
	}
	return nil
}

func (m *mockUserRepository) GetProfile(institutionID int64, id string) (*models.User, error) {
	if m.getProfileFunc != nil {
		return m.getProfileFunc(institutionID, id)
	}
	return nil, nil
}

func (m *mockUserRepository) UpdateProfile(user *models.User) error {
	if m.updateProfileFunc != nil {
		return m.updateProfileFunc(user)
	}
	return nil
}
