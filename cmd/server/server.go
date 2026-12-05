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
	"campuscore/internal/observability"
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
	notificationCfg config.NotificationConfig,
	emailSender notification.EmailSender,
	publicBaseURL string,
	environment string,
) (*http.Server, *notification.Worker, error) {

	// Authentication.
	sessionManager := auth.NewSessionManager()
	sessionRevocations := repository.NewPostgresSessionRevocationStore(db)
	authMiddleware := middleware.NewAuthGatekeeper(sessionManager, sessionRevocations)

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
	var notificationCipher notification.PayloadCipher
	if len([]byte(notificationCfg.PayloadEncryptionKey)) == 32 {
		cipher, err := notification.NewAESGCMCipher([]byte(notificationCfg.PayloadEncryptionKey))
		if err != nil {
			return nil, nil, err
		}
		notificationCipher = cipher
	}
	notificationRepo := repository.NewPostgresNotificationRepository(db, notificationCipher)
	notificationSenders := make(map[notification.Channel]notification.Sender)
	if emailSender != nil {
		notificationSenders[notification.ChannelEmail] = emailSender
	}
	if notificationCfg.SMSAPIURL != "" {
		smsSender, err := notification.NewHTTPSMSSender(
			notificationCfg.SMSAPIURL,
			notificationCfg.SMSAPIToken,
			notificationCfg.SMSSenderID,
			nil,
		)
		if err != nil {
			return nil, nil, err
		}
		notificationSenders[notification.ChannelSMS] = smsSender
	}
	worker := notification.NewWorker(notificationCfg.QueueSize)
	if err := worker.Configure(
		notificationRepo,
		notificationSenders,
		notificationCipher,
		notificationCfg.WorkerPoolSize,
		notificationCfg.RetryDelay,
	); err != nil {
		return nil, nil, err
	}
	worker.Start()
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
		notificationCfg.MaxRetries,
	)
	availableChannels := make([]string, 0, len(notificationSenders))
	for channel := range notificationSenders {
		availableChannels = append(availableChannels, string(channel))
	}
	notificationService.SetAvailableChannels(availableChannels...)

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
		academicService,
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
			EmailSender:     emailSender,
			EmailQueue:      notificationRepo,
			MaxEmailRetries: notificationCfg.MaxRetries,
			PublicBaseURL:   publicBaseURL,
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
	authHandler := api.NewAuthHandler(userRepo, sessionManager, sessionRevocations, authCfg.CookieSecure)
	refreshHandler := api.NewRefreshHandler(sessionRevocations)

	studentHandler := api.NewStudentHandler(
		academicService,
		ticketService,
	)

	lecturerHandler := api.NewLecturerHandler(
		governanceService,
	)

	paymentHandler := api.NewPaymentHandlerWithOwnership(
		paymentService,
		paymentGatewayService,
		userRepo,
		billingRepo,
	)
	notificationHandler := api.NewNotificationHandler(notificationService)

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
		notificationHandler,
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
	metrics := observability.NewHTTPMetrics()
	mux.Handle("GET /readyz", readinessHandler(db))
	mux.Handle("GET /metrics", metrics.Handler())
	tenantMiddleware := middleware.NewTenantMiddleware(
		institutionRepo,
		tenantCfg.BaseDomain,
		tenantCfg.DefaultSlug,
		environment,
	)

	mux.Handle(
		"/api/student/dashboard",
		middleware.JWTAuth(sessionRevocations,
			http.HandlerFunc(
				dashboardHandler.GetStudentDashboard,
			),
		),
	)

	mux.Handle(
		"/api/student/register-course",
		middleware.JWTAuth(sessionRevocations,
			http.HandlerFunc(
				registrationHandler.RegisterCourse,
			),
		),
	)

	mux.Handle(
		"/api/student/courses",
		middleware.JWTAuth(sessionRevocations,
			http.HandlerFunc(
				registrationHandler.GetStudentCourses,
			),
		),
	)

	mux.Handle(
		"/api/student/drop-course",
		middleware.JWTAuth(sessionRevocations,
			http.HandlerFunc(
				registrationHandler.DropCourse,
			),
		),
	)

	mux.Handle(
		"/api/student/results",
		middleware.JWTAuth(sessionRevocations,
			http.HandlerFunc(resultHandler.StudentResults),
		),
	)

	mux.Handle(
		"/api/student/transcript",
		middleware.JWTAuth(sessionRevocations,
			http.HandlerFunc(transcriptHandler.Student),
		),
	)

	server := &http.Server{
		Addr:         cfg.Host + ":" + cfg.Port,
		Handler:      composeHTTPHandler(mux, tenantMiddleware, metrics),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	return server, worker, nil
}

func composeHTTPHandler(
	router http.Handler,
	tenantMiddleware *middleware.TenantMiddleware,
	metrics *observability.HTTPMetrics,
) http.Handler {
	return middleware.Logger(
		metrics.Middleware(
			middleware.Recovery(
				tenantMiddleware.Resolve(router),
			),
		),
	)
}
