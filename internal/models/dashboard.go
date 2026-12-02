package models

type StudentDashboard struct {
	Profile             *User          `json:"profile"`
	RegisteredCourses   []Enrollment   `json:"registered_courses"`
	OutstandingInvoices []Invoice      `json:"outstanding_invoices"`
	Notifications       []Notification `json:"notifications"`
	RecentResults       []Result       `json:"recent_results"`
	UnreadNotifications int            `json:"unread_notifications"`
	CGPA                float64        `json:"cgpa"`
}

type StudentDashboardResults struct {
	Recent []Result
	CGPA   float64
}

type StudentDashboardNotifications struct {
	Recent      []Notification
	UnreadCount int
}
