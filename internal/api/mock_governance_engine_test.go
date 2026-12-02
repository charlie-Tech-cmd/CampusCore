package api

import "campuscore/internal/models"

type mockGovernanceEngine struct {
	processApprovalAdvanceFunc   func(int64, string, models.UserRole, string) error
	processApprovalRejectionFunc func(int64, string, models.UserRole, string, string) error
}

func (m *mockGovernanceEngine) ProcessApprovalAdvance(
	institutionID int64,
	courseCode string,
	role models.UserRole,
	staffID string,
) error {
	if m.processApprovalAdvanceFunc != nil {
		return m.processApprovalAdvanceFunc(institutionID, courseCode, role, staffID)
	}
	return nil
}

func (m *mockGovernanceEngine) ProcessApprovalRejection(
	institutionID int64,
	courseCode string,
	role models.UserRole,
	staffID string,
	remarks string,
) error {
	if m.processApprovalRejectionFunc != nil {
		return m.processApprovalRejectionFunc(institutionID, courseCode, role, staffID, remarks)
	}
	return nil
}
