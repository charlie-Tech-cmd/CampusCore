package services

import (
	"context"

	"campuscore/internal/models"
)

const dashboardRecentItemsLimit = 5

type DashboardService struct {
	users         models.UserRepository
	enrollments   models.EnrollmentRepository
	billing       models.BillingRepository
	notifications models.NotificationRepository
	results       models.ResultRepository
}

func NewDashboardService(
	users models.UserRepository,
	enrollments models.EnrollmentRepository,
	billing models.BillingRepository,
	notifications models.NotificationRepository,
	results models.ResultRepository,
) *DashboardService {

	return &DashboardService{
		users:         users,
		enrollments:   enrollments,
		billing:       billing,
		notifications: notifications,
		results:       results,
	}
}

func (s *DashboardService) GetStudentDashboard(
	ctx context.Context,
	institutionID int64,
	studentID string,
) (*models.StudentDashboard, error) {

	profile, err := s.users.GetProfile(institutionID, studentID)
	if err != nil {
		return nil, err
	}

	courses, err := s.enrollments.FindByStudent(institutionID, studentID)
	if err != nil {
		return nil, err
	}

	invoices, err := s.billing.FindOutstandingInvoices(
		institutionID,
		studentID,
		"student",
	)
	if err != nil {
		return nil, err
	}

	notifications, err := s.notifications.GetStudentDashboardNotifications(
		ctx,
		institutionID,
		studentID,
		dashboardRecentItemsLimit,
	)
	if err != nil {
		return nil, err
	}

	results, err := s.results.GetStudentDashboardResults(
		ctx,
		institutionID,
		studentID,
		dashboardRecentItemsLimit,
	)
	if err != nil {
		return nil, err
	}

	return &models.StudentDashboard{
		Profile:             profile,
		RegisteredCourses:   courses,
		OutstandingInvoices: invoices,
		Notifications:       notifications.Recent,
		UnreadNotifications: notifications.UnreadCount,
		RecentResults:       results.Recent,
		CGPA:                results.CGPA,
	}, nil
}
