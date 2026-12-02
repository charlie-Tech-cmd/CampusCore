package main

import (
	"database/sql"
	"net/http"

	"campuscore/internal/api"
	"campuscore/internal/auth"
	"campuscore/internal/config"
	"campuscore/internal/governance"
	"campuscore/internal/middleware"
	"campuscore/internal/notification"
	"campuscore/internal/payments"
	"campuscore/internal/repository"
	"campuscore/internal/services"
)

// Background worker.
func newServer(
	db *sql.DB,
	cfg config.ServerConfig,
	authCfg config.AuthConfig,
	tenantCfg config.TenantConfig,
	paymentCfg config.PaymentConfig,
	emailSender notification.EmailSender,
	publicBaseURL string,
	environment string,
) (*http.Server, *notification.Worker) {
	worker := notification.NewWorker(100)
	worker.Start()

	// Authentication.
	sessionManager := auth.NewSessionManager()
	authMiddleware := middleware.NewAuthGatekeeper(sessionManager)

	// Repositories.
	userRepo := repository.NewPostgresUserRepository(db)
	institutionRepo := repository.NewPostgresInstitutionRepository(db)
	govRepo := repository.NewPostgresGovernanceRepository(db)
	finRepo := repository.NewPostgresFinancialRepository(db)
	departmentRepo := repository.NewPostgresDepartmentRepository(db)
	facultyRepo := repository.NewPostgresFacultyRepository(db)
	enrollmentRepo := repository.NewPostgresEnrollmentRepository(db)
	courseRepo := repository.NewPostgresCourseRepository(db)
	resultRepo := repository.NewPostgresResultRepository(db)
	attendanceRepo := repository.NewPostgresAttendanceRepository(db)
	notificationRepo := repository.NewPostgresNotificationRepository(db)
	admissionRepo := repository.NewPostgresAdmissionRepository(db)
	billingRepo := repository.NewPostgresBillingRepository(db)
	paymentGatewayRepo := repository.NewPostgresPaymentGatewayRepository(db)
	reportRepo := repository.NewPostgresReportRepository(db)

	billingService := services.NewBillingService(
		billingRepo,
	)

	notificationService := services.NewNotificationService(
		notificationRepo,
		worker,
	)

	// Services.
	academicService := services.NewAcademicService(db)
	ticketService := services.NewTicketService(finRepo)
	clearanceService := services.NewClearanceService(finRepo)
	paymentService := services.NewPaymentService(
		finRepo,
		notificationService,
		nil,
	)
	paymentRegistry, err := payments.NewRegistry(payments.NewPaystackProvider(nil))
	if err != nil {
		panic(err)
	}
	var paymentCipher payments.Cipher
	if len([]byte(paymentCfg.EncryptionKey)) == 32 {
		paymentCipher, err = payments.NewAESGCMCipher([]byte(paymentCfg.EncryptionKey))
		if err != nil {
			panic(err)
		}
	}
	paymentGatewayService := services.NewPaymentGatewayService(
		paymentRegistry,
		paymentGatewayRepo,
		finRepo,
		paymentCipher,
	)
	governanceService := governance.NewEngine(govRepo)

	departmentService := services.NewDepartmentService(departmentRepo)
	facultyService := services.NewFacultyService(facultyRepo)
	courseService := services.NewCourseService(courseRepo)

	registrationService := services.NewRegistrationService(
		userRepo,
		courseRepo,
		enrollmentRepo,
	)
	resultService := services.NewResultService(resultRepo)

	transcriptService := services.NewTranscriptService(
		userRepo,
		courseRepo,
		resultRepo,
		departmentRepo,
		facultyRepo,
	)

	attendanceService := services.NewAttendanceService(
		attendanceRepo,
	)
	admissionService := services.NewAdmissionService(
		admissionRepo,
		services.AdmissionOptions{
			EmailSender:   emailSender,
			PublicBaseURL: publicBaseURL,
		},
	)
	reportService := services.NewReportService(reportRepo)
	userService := services.NewUserService(userRepo)

	dashboardService := services.NewDashboardService(
		userRepo,
		enrollmentRepo,
		billingRepo,
		notificationRepo,
		resultRepo,
	)

	// Handlers.
	authHandler := api.NewAuthHandler(userRepo, sessionManager, authCfg.CookieSecure)
	refreshHandler := api.NewRefreshHandler()

	studentHandler := api.NewStudentHandler(
		academicService,
		ticketService,
	)

	lecturerHandler := api.NewLecturerHandler(
		governanceService,
	)

	paymentHandler := api.NewPaymentHandler(
		paymentService,
		paymentGatewayService,
	)

	departmentHandler := api.NewDepartmentHandler(
		departmentService,
	)

	facultyHandler := api.NewFacultyHandler(
		facultyService,
	)

	courseHandler := api.NewCourseHandler(
		courseService,
	)

	registrationHandler := api.NewRegistrationHandler(
		registrationService,
	)

	resultHandler := api.NewResultHandler(
		resultService,
	)

	transcriptHandler := api.NewTranscriptHandler(
		transcriptService,
	)

	attendanceHandler := api.NewAttendanceHandler(
		attendanceService,
	)

	admissionHandler := api.NewAdmissionHandler(
		admissionService,
	)

	reportHandler := api.NewReportHandler(
		reportService)

	userHandler := api.NewUserHandler(userService)

	dashboardHandler := api.NewDashboardHandler(
		dashboardService,
	)

	// Prevent unused variable errors.
	_ = clearanceService
	_ = billingService

	// Register routes.
	mux := registerRoutes(
		authMiddleware,
		authHandler,
		refreshHandler,
		studentHandler,
		dashboardHandler,
		lecturerHandler,
		paymentHandler,
		departmentHandler,
		facultyHandler,
		registrationHandler,
		resultHandler,
		courseHandler,
		attendanceHandler,
		admissionHandler,
		transcriptHandler,
		userHandler,
		reportHandler,
	)
	tenantMiddleware := middleware.NewTenantMiddleware(
		institutionRepo,
		tenantCfg.BaseDomain,
		tenantCfg.DefaultSlug,
		environment,
	)

	mux.Handle(
		"/api/student/dashboard",
		middleware.JWTAuth(
			http.HandlerFunc(
				dashboardHandler.GetStudentDashboard,
			),
		),
	)

	mux.Handle(
		"/api/student/register-course",
		middleware.JWTAuth(
			http.HandlerFunc(
				registrationHandler.RegisterCourse,
			),
		),
	)

	mux.Handle(
		"/api/student/courses",
		middleware.JWTAuth(
			http.HandlerFunc(
				registrationHandler.GetStudentCourses,
			),
		),
	)

	mux.Handle(
		"/api/student/drop-course",
		middleware.JWTAuth(
			http.HandlerFunc(
				registrationHandler.DropCourse,
			),
		),
	)

	mux.Handle(
		"/api/student/results",
		middleware.JWTAuth(
			http.HandlerFunc(resultHandler.StudentResults),
		),
	)

	mux.Handle(
		"/api/student/transcript",
		middleware.JWTAuth(
			http.HandlerFunc(transcriptHandler.Student),
		),
	)

	server := &http.Server{
		Addr:         cfg.Host + ":" + cfg.Port,
		Handler:      middleware.Recovery(middleware.Logger(tenantMiddleware.Resolve(mux))),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	return server, worker
}
