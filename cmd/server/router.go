package main

import (
	"encoding/json"
	"net/http"

	"campuscore/internal/api"
	"campuscore/internal/middleware"
)

func registerRoutes(
	authMiddleware *middleware.AuthGatekeeper,
	authHandler *api.AuthHandler,
	refreshHandler *api.RefreshHandler,
	studentHandler *api.StudentHandler,
	dashboardHandler *api.DashboardHandler,
	lecturerHandler *api.LecturerHandler,
	paymentHandler *api.PaymentHandler,
	notificationHandler *api.NotificationHandler,
	departmentHandler *api.DepartmentHandler,
	facultyHandler *api.FacultyHandler,
	registrationHandler *api.RegistrationHandler,
	resultHandler *api.ResultHandler,
	courseHandler *api.CourseHandler,
	attendanceHandler *api.AttendanceHandler,
	admissionHandler *api.AdmissionHandler,
	transcriptHandler *api.TranscriptHandler,
	userHandler *api.UserHandler,
	reportHandler *api.ReportHandler,
) *http.ServeMux {

	mux := http.NewServeMux()

	// Results
	mux.Handle(
		"/api/v1/results/submit",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(resultHandler.Submit),
			),
		),
	)

	mux.Handle(
		"/api/v1/results/student",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole(
				"student",
			)(
				http.HandlerFunc(resultHandler.StudentResults),
			),
		),
	)

	mux.Handle(
		"/api/v1/results/course",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(resultHandler.CourseResults),
			),
		),
	)

	mux.Handle(
		"/api/v1/results/update",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(resultHandler.Update),
			),
		),
	)

	mux.Handle(
		"/api/v1/results/delete",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(resultHandler.Delete),
			),
		),
	)
	// Home
	mux.HandleFunc("/", homeHandler)

	// Health
	mux.HandleFunc("/health", healthHandler)

	// Authentication
	mux.HandleFunc("/api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("/api/v1/auth/login", authHandler.Login)
	mux.Handle(
		"/api/v1/auth/logout",
		authMiddleware.Authenticate(http.HandlerFunc(authHandler.Logout)),
	)
	mux.HandleFunc("/api/v1/auth/refresh", refreshHandler.RefreshToken)

	mux.HandleFunc("POST /admission/apply", admissionHandler.SubmitApplication)
	mux.Handle(
		"GET /admission",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(http.HandlerFunc(admissionHandler.ListApplications)),
		),
	)
	mux.Handle(
		"GET /admission/application",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(http.HandlerFunc(admissionHandler.GetApplication)),
		),
	)
	mux.Handle(
		"POST /admission/approve",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(http.HandlerFunc(admissionHandler.ApproveApplication)),
		),
	)
	mux.Handle(
		"POST /admission/reject",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(http.HandlerFunc(admissionHandler.RejectApplication)),
		),
	)
	mux.Handle(
		"POST /admission/enroll",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(http.HandlerFunc(admissionHandler.EnrollApplication)),
		),
	)
	mux.HandleFunc("POST /admission/documents", admissionHandler.UploadDocument)
	mux.Handle(
		"GET /admission/documents",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(http.HandlerFunc(admissionHandler.ListDocuments)),
		),
	)
	mux.Handle(
		"GET /admission/documents/file",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(http.HandlerFunc(admissionHandler.DownloadDocument)),
		),
	)
	mux.Handle(
		"POST /admission/documents/verify",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(http.HandlerFunc(admissionHandler.VerifyDocument)),
		),
	)
	mux.Handle(
		"POST /admission/offer",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(http.HandlerFunc(admissionHandler.IssueOffer)),
		),
	)
	mux.HandleFunc("/admission/offer/accept", admissionHandler.AcceptOffer)
	mux.HandleFunc("/admission/account/activate", admissionHandler.ActivateAccount)
	mux.Handle(
		"POST /admission/account/resend-activation",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(http.HandlerFunc(admissionHandler.ResendActivation)),
		),
	)

	mux.Handle(
		"/api/v1/auth/me",
		authMiddleware.Authenticate(
			http.HandlerFunc(authHandler.Me),
		),
	)

	mux.Handle(
		"POST /api/v1/reports/dashboard",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(reportHandler.DashboardSummary),
			),
		),
	)
	mux.Handle(
		"GET /api/v1/reports/admissions",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(reportHandler.AdmissionReport),
			),
		),
	)

	// Faculties
	mux.Handle(
		"/api/v1/faculties",
		authMiddleware.Authenticate(
			http.HandlerFunc(facultyHandler.List),
		),
	)

	mux.Handle(
		"/api/v1/student/dashboard",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("student")(
				http.HandlerFunc(dashboardHandler.GetStudentDashboard),
			),
		),
	)

	// Student
	mux.Handle(
		"POST /api/v1/student/courses/register",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("student")(
				http.HandlerFunc(registrationHandler.RegisterCourse),
			),
		),
	)
	mux.Handle(
		"GET /api/v1/student/courses",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("student")(
				http.HandlerFunc(registrationHandler.GetStudentCourses),
			),
		),
	)
	mux.Handle(
		"DELETE /api/v1/student/courses",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("student")(
				http.HandlerFunc(registrationHandler.DropCourse),
			),
		),
	)

	mux.Handle(
		"/api/v1/student/support/tickets",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("student")(
				http.HandlerFunc(studentHandler.SubmitTicket),
			),
		),
	)

	mux.Handle(
		"/api/v1/student/profile",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("student")(
				http.HandlerFunc(studentHandler.GetProfile),
			),
		),
	)

	mux.Handle(
		"/api/v1/student/profile/update",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("student")(
				http.HandlerFunc(studentHandler.UpdateProfile),
			),
		),
	)

	// Attendance
	mux.Handle(
		"/api/v1/attendance/mark",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(attendanceHandler.MarkAttendance),
			),
		),
	)

	mux.Handle(
		"/api/v1/attendance/get",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole(
				"student",
				"lecturer",
				"admin",
			)(
				http.HandlerFunc(attendanceHandler.GetAttendance),
			),
		),
	)

	mux.Handle(
		"/api/v1/attendance/list",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(attendanceHandler.ListAttendance),
			),
		),
	)

	mux.Handle(
		"/api/v1/attendance/student",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("student", "admin")(
				http.HandlerFunc(attendanceHandler.ListStudentAttendance),
			),
		),
	)

	mux.Handle(
		"/api/v1/attendance/course",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(attendanceHandler.ListCourseAttendance),
			),
		),
	)

	mux.Handle(
		"/api/v1/attendance/lecturer",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("lecturer", "admin")(
				http.HandlerFunc(attendanceHandler.ListLecturerAttendance),
			),
		),
	)

	mux.Handle(
		"/api/v1/attendance/update",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(attendanceHandler.UpdateAttendance),
			),
		),
	)

	mux.Handle(
		"/api/v1/attendance/delete",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(attendanceHandler.DeleteAttendance),
			),
		),
	)

	// Courses
	mux.Handle(
		"/api/v1/courses",
		authMiddleware.Authenticate(
			http.HandlerFunc(courseHandler.List),
		),
	)

	mux.Handle(
		"/api/v1/courses/create",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole(
				"admin",
			)(
				http.HandlerFunc(courseHandler.Create),
			),
		),
	)

	mux.Handle(
		"/api/v1/courses/get",
		authMiddleware.Authenticate(
			http.HandlerFunc(courseHandler.Get),
		),
	)

	mux.Handle(
		"/api/v1/courses/update",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole(
				"admin",
			)(
				http.HandlerFunc(courseHandler.Update),
			),
		),
	)

	mux.Handle(
		"/api/v1/courses/delete",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole(
				"admin",
			)(
				http.HandlerFunc(courseHandler.Delete),
			),
		),
	)

	mux.Handle(
		"/api/v1/courses/department",
		authMiddleware.Authenticate(
			http.HandlerFunc(courseHandler.ListByDepartment),
		),
	)

	// Payments
	mux.Handle(
		"/api/v1/payments",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("bursar", "admin")(
				http.HandlerFunc(paymentHandler.VerifyPayment),
			),
		),
	)
	mux.Handle(
		"/api/v1/payments/initialize",
		authMiddleware.Authenticate(
			http.HandlerFunc(paymentHandler.Initialize),
		),
	)
	mux.HandleFunc("/api/v1/payments/webhook", paymentHandler.Webhook)
	mux.Handle(
		"/api/v1/payments/config",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin", "bursar")(
				http.HandlerFunc(paymentHandler.ConfigStatus),
			),
		),
	)
	mux.Handle(
		"/api/v1/payments/config/update",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin", "bursar")(
				http.HandlerFunc(paymentHandler.SaveConfig),
			),
		),
	)
	mux.Handle(
		"/api/v1/payments/config/test",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin", "bursar")(
				http.HandlerFunc(paymentHandler.TestConnection),
			),
		),
	)
	mux.Handle(
		"/api/v1/payments/refund",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin", "bursar")(
				http.HandlerFunc(paymentHandler.Refund),
			),
		),
	)

	mux.Handle(
		"GET /api/v1/notifications",
		authMiddleware.Authenticate(http.HandlerFunc(notificationHandler.List)),
	)
	mux.Handle(
		"POST /api/v1/notifications/read",
		authMiddleware.Authenticate(http.HandlerFunc(notificationHandler.MarkAsRead)),
	)
	mux.Handle(
		"POST /api/v1/notifications/read-all",
		authMiddleware.Authenticate(http.HandlerFunc(notificationHandler.MarkAllAsRead)),
	)
	mux.Handle(
		"/api/v1/notifications/settings/channels",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(notificationHandler.Channels),
			),
		),
	)
	mux.Handle(
		"/api/v1/notifications/settings/templates",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(notificationHandler.Templates),
			),
		),
	)
	mux.Handle(
		"/api/v1/notifications/settings/dead-letter",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(notificationHandler.DeadLetters),
			),
		),
	)

	mux.Handle(
		"/students/profile",
		authMiddleware.Authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet:
				userHandler.GetProfile(w, r)
			case http.MethodPut:
				userHandler.UpdateProfile(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})),
	)

	// Lecturer
	mux.Handle(
		"/api/v1/faculty/results/advance",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole(
				"lecturer",
				"admin",
			)(
				http.HandlerFunc(lecturerHandler.AdvanceApproval),
			),
		),
	)

	// Departments
	mux.Handle(
		"/api/v1/departments",
		authMiddleware.Authenticate(
			http.HandlerFunc(departmentHandler.List),
		),
	)

	mux.Handle(
		"/api/v1/departments/create",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(departmentHandler.Create),
			),
		),
	)

	mux.Handle(
		"/api/v1/departments/get",
		authMiddleware.Authenticate(
			http.HandlerFunc(departmentHandler.Get),
		),
	)

	mux.Handle(
		"/api/v1/departments/update",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(departmentHandler.Update),
			),
		),
	)

	mux.Handle(
		"/api/v1/departments/delete",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("admin")(
				http.HandlerFunc(departmentHandler.Delete),
			),
		),
	)
	mux.Handle(
		"/api/v1/faculty/results/reject",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole(
				"lecturer",
				"admin",
			)(
				http.HandlerFunc(lecturerHandler.RejectApproval),
			),
		),
	)

	mux.Handle(
		"/api/v1/student/transcript",
		authMiddleware.Authenticate(
			authMiddleware.RequireRole("student")(
				http.HandlerFunc(transcriptHandler.Student),
			),
		),
	)
	return mux
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := map[string]any{
		"application": "CampusCore API",
		"version":     "v1",
		"status":      "running",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	response := map[string]string{
		"status": "healthy",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
