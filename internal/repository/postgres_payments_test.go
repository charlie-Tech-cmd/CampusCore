package repository

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"campuscore/internal/models"
	"campuscore/internal/tenant"

	"github.com/DATA-DOG/go-sqlmock"
)

func financialTestContext() context.Context {
	return tenant.WithInstitutionID(context.Background(), 1)
}

func TestNewPostgresFinancialRepository(t *testing.T) {
	repo := NewPostgresFinancialRepository(nil)

	if repo == nil {
		t.Fatal("expected repository, got nil")
	}

	if repo.db != nil {
		t.Fatal("expected nil db")
	}
}

func TestGetFeeStructure_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                SELECT
                        id,
                        institution_id,
                        department_id,
                        level,
                        fee_type,
                        amount_required,
                        session
                FROM fee_structures
                WHERE institution_id = $1
                        AND department_id = $2
                        AND level = $3
                        AND fee_type = $4
                        AND session = $5
        `)

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"department_id",
		"level",
		"fee_type",
		"amount_required",
		"session",
	}).AddRow(
		1,
		1,
		2,
		300,
		"school_fees",
		50000.00,
		"2025/2026",
	)

	mock.ExpectQuery(query).
		WithArgs(int64(1), 2, 300, "school_fees", "2025/2026").
		WillReturnRows(rows)

	fee, err := repo.GetFeeStructure(
		financialTestContext(),
		2,
		300,
		"school_fees",
		"2025/2026",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := &models.FeeStructure{
		ID:             1,
		InstitutionID:  1,
		DepartmentID:   2,
		Level:          300,
		FeeType:        "school_fees",
		AmountRequired: 50000,
		Session:        "2025/2026",
	}

	if *fee != *expected {
		t.Fatalf("expected %+v, got %+v", *expected, *fee)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestGetFeeStructure_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                SELECT
                        id,
                        institution_id,
                        department_id,
                        level,
                        fee_type,
                        amount_required,
                        session
                FROM fee_structures
                WHERE institution_id = $1
                        AND department_id = $2
                        AND level = $3
                        AND fee_type = $4
                        AND session = $5
        `)

	mock.ExpectQuery(query).
		WithArgs(int64(1), 2, 300, "school_fees", "2025/2026").
		WillReturnError(sql.ErrNoRows)

	fee, err := repo.GetFeeStructure(
		financialTestContext(),
		2,
		300,
		"school_fees",
		"2025/2026",
	)

	if err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}

	if fee != nil {
		t.Fatal("expected nil fee")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestGetFeeStructure_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                SELECT
                        id,
                        institution_id,
                        department_id,
                        level,
                        fee_type,
                        amount_required,
                        session
                FROM fee_structures
                WHERE institution_id = $1
                        AND department_id = $2
                        AND level = $3
                        AND fee_type = $4
                        AND session = $5
        `)

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"department_id",
		"level",
		"fee_type",
		"amount_required",
		"session",
	}).AddRow(
		"invalid", // ID should be an integer
		1,
		2,
		300,
		"school_fees",
		50000.00,
		"2025/2026",
	)

	mock.ExpectQuery(query).
		WithArgs(int64(1), 2, 300, "school_fees", "2025/2026").
		WillReturnRows(rows)

	fee, err := repo.GetFeeStructure(
		financialTestContext(),
		2,
		300,
		"school_fees",
		"2025/2026",
	)

	if err == nil {
		t.Fatal("expected scan error, got nil")
	}

	if fee != nil {
		t.Fatal("expected nil fee")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRecordPayment_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	payment := &models.FeePayment{
		StudentID:        "STU001",
		GatewayReference: "PAY123",
		AmountPaid:       50000,
		FeeType:          "school_fees",
		Session:          "2025/2026",
		Status:           "successful",
	}

	query := regexp.QuoteMeta(`
                INSERT INTO fee_payments
                        (institution_id,
                         student_id,
                         gateway_reference,
                         amount_paid,
                         fee_type,
                         session,
                         status)
                VALUES ($1, $2, $3, $4, $5, $6, $7)
        `)

	mock.ExpectExec(query).
		WithArgs(
			int64(1),
			payment.StudentID,
			payment.GatewayReference,
			payment.AmountPaid,
			payment.FeeType,
			payment.Session,
			payment.Status,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.RecordPayment(financialTestContext(), payment)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRecordPayment_ExecError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	payment := &models.FeePayment{
		StudentID:        "STU001",
		GatewayReference: "PAY123",
		AmountPaid:       50000,
		FeeType:          "school_fees",
		Session:          "2025/2026",
		Status:           "successful",
	}

	query := regexp.QuoteMeta(`
                INSERT INTO fee_payments
                        (institution_id,
                         student_id,
                         gateway_reference,
                         amount_paid,
                         fee_type,
                         session,
                         status)
                VALUES ($1, $2, $3, $4, $5, $6, $7)
        `)

	mock.ExpectExec(query).
		WithArgs(
			int64(1),
			payment.StudentID,
			payment.GatewayReference,
			payment.AmountPaid,
			payment.FeeType,
			payment.Session,
			payment.Status,
		).
		WillReturnError(errors.New("insert failed"))

	err = repo.RecordPayment(financialTestContext(), payment)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "insert failed" {
		t.Fatalf("expected insert failed, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCheckPaymentExists_True(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                SELECT EXISTS(
                        SELECT 1
                        FROM fee_payments
                        WHERE institution_id = $1 AND gateway_reference = $2
                )
        `)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "PAY123").
		WillReturnRows(
			sqlmock.NewRows([]string{"exists"}).
				AddRow(true),
		)

	exists, err := repo.CheckPaymentExists(financialTestContext(), "PAY123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !exists {
		t.Fatal("expected payment to exist")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCheckPaymentExists_False(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                SELECT EXISTS(
                        SELECT 1
                        FROM fee_payments
                        WHERE institution_id = $1 AND gateway_reference = $2
                )
        `)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "PAY999").
		WillReturnRows(
			sqlmock.NewRows([]string{"exists"}).
				AddRow(false),
		)

	exists, err := repo.CheckPaymentExists(financialTestContext(), "PAY999")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if exists {
		t.Fatal("expected payment not to exist")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCheckPaymentExists_QueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                SELECT EXISTS(
                        SELECT 1
                        FROM fee_payments
                        WHERE institution_id = $1 AND gateway_reference = $2
                )
        `)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "PAY123").
		WillReturnError(errors.New("database error"))

	exists, err := repo.CheckPaymentExists(financialTestContext(), "PAY123")

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if exists {
		t.Fatal("expected exists to be false")
	}

	if err.Error() != "database error" {
		t.Fatalf("expected database error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestGetStudentClearanceStatus_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                SELECT
                        sc.id,
                        sc.institution_id,
                        sc.student_id,
                        sc.office_id,
                        co.office_name,
                        sc.status,
                        sc.assigned_staff_id,
                        sc.updated_at
                FROM student_clearances sc
                JOIN clearance_offices co
                        ON sc.office_id = co.id AND co.institution_id = sc.institution_id
                WHERE sc.institution_id = $1 AND sc.student_id = $2
        `)

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"student_id",
		"office_id",
		"office_name",
		"status",
		"assigned_staff_id",
		"updated_at",
	}).AddRow(
		1,
		1,
		"STU001",
		2,
		"Bursary",
		"approved",
		"STAFF001",
		time.Now(),
	)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "STU001").
		WillReturnRows(rows)

	clearances, err := repo.GetStudentClearanceStatus(
		financialTestContext(),
		"STU001",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(clearances) != 1 {
		t.Fatalf("expected 1 clearance, got %d", len(clearances))
	}

	if clearances[0].StudentID != "STU001" {
		t.Fatalf("expected STU001, got %s", clearances[0].StudentID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestGetStudentClearanceStatus_QueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                SELECT
                        sc.id,
                        sc.institution_id,
                        sc.student_id,
                        sc.office_id,
                        co.office_name,
                        sc.status,
                        sc.assigned_staff_id,
                        sc.updated_at
                FROM student_clearances sc
                JOIN clearance_offices co
                        ON sc.office_id = co.id AND co.institution_id = sc.institution_id
                WHERE sc.institution_id = $1 AND sc.student_id = $2
        `)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "STU001").
		WillReturnError(errors.New("query failed"))

	_, err = repo.GetStudentClearanceStatus(financialTestContext(), "STU001")

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "query failed" {
		t.Fatalf("expected query failed, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestGetStudentClearanceStatus_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                SELECT
                        sc.id,
                        sc.institution_id,
                        sc.student_id,
                        sc.office_id,
                        co.office_name,
                        sc.status,
                        sc.assigned_staff_id,
                        sc.updated_at
                FROM student_clearances sc
                JOIN clearance_offices co
                        ON sc.office_id = co.id AND co.institution_id = sc.institution_id
                WHERE sc.institution_id = $1 AND sc.student_id = $2
        `)

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"student_id",
		"office_id",
		"office_name",
		"status",
		"assigned_staff_id",
		"updated_at",
	}).AddRow(
		"invalid",
		1,
		"STU001",
		2,
		"Bursary",
		"approved",
		"STAFF001",
		time.Now(),
	)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "STU001").
		WillReturnRows(rows)

	_, err = repo.GetStudentClearanceStatus(financialTestContext(), "STU001")

	if err == nil {
		t.Fatal("expected scan error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestGetStudentClearanceStatus_EmptyResult(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                SELECT
                        sc.id,
                        sc.institution_id,
                        sc.student_id,
                        sc.office_id,
                        co.office_name,
                        sc.status,
                        sc.assigned_staff_id,
                        sc.updated_at
                FROM student_clearances sc
                JOIN clearance_offices co
                        ON sc.office_id = co.id AND co.institution_id = sc.institution_id
                WHERE sc.institution_id = $1 AND sc.student_id = $2
        `)

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"student_id",
		"office_id",
		"office_name",
		"status",
		"assigned_staff_id",
		"updated_at",
	})

	mock.ExpectQuery(query).
		WithArgs(int64(1), "STU001").
		WillReturnRows(rows)

	clearances, err := repo.GetStudentClearanceStatus(
		financialTestContext(),
		"STU001",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(clearances) != 0 {
		t.Fatalf("expected 0 records, got %d", len(clearances))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestGetStudentClearanceStatus_RowsError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                SELECT
                        sc.id,
                        sc.institution_id,
                        sc.student_id,
                        sc.office_id,
                        co.office_name,
                        sc.status,
                        sc.assigned_staff_id,
                        sc.updated_at
                FROM student_clearances sc
                JOIN clearance_offices co
                        ON sc.office_id = co.id AND co.institution_id = sc.institution_id
                WHERE sc.institution_id = $1 AND sc.student_id = $2
        `)

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"student_id",
		"office_id",
		"office_name",
		"status",
		"assigned_staff_id",
		"updated_at",
	}).
		AddRow(
			1,
			1,
			"STU001",
			2,
			"Bursary",
			"approved",
			"STAFF001",
			time.Now(),
		).
		RowError(0, errors.New("row iteration error"))

	mock.ExpectQuery(query).
		WithArgs(int64(1), "STU001").
		WillReturnRows(rows)

	_, err = repo.GetStudentClearanceStatus(
		financialTestContext(),
		"STU001",
	)

	if err == nil {
		t.Fatal("expected row iteration error")
	}

	if err.Error() != "row iteration error" {
		t.Fatalf("expected row iteration error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateClearanceStatus_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                UPDATE student_clearances
                SET
                        status = $3,
                        assigned_staff_id = $4,
                        updated_at = NOW()
                WHERE institution_id = $1
                        AND student_id = $2
                        AND office_id = $5
        `)

	mock.ExpectExec(query).
		WithArgs(
			int64(1),
			"STU001",
			models.ClearanceStatus("approved"),
			"STAFF001",
			2,
		).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.UpdateClearanceStatus(
		financialTestContext(),
		"STU001",
		2,
		models.ClearanceStatus("approved"),
		"STAFF001",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateClearanceStatus_ExecError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                UPDATE student_clearances
                SET
                        status = $3,
                        assigned_staff_id = $4,
                        updated_at = NOW()
                WHERE institution_id = $1
                        AND student_id = $2
                        AND office_id = $5
        `)

	mock.ExpectExec(query).
		WithArgs(
			int64(1),
			"STU001",
			models.ClearanceStatus("approved"),
			"STAFF001",
			2,
		).
		WillReturnError(errors.New("update failed"))

	err = repo.UpdateClearanceStatus(
		financialTestContext(),
		"STU001",
		2,
		models.ClearanceStatus("approved"),
		"STAFF001",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "update failed" {
		t.Fatalf("expected update failed, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateTicket_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                INSERT INTO support_tickets
                        (institution_id,
                         student_id,
                         category,
                         status,
                         subject,
                         message)
                VALUES ($1, $2, $3, $4, $5, $6)
        `)

	ticket := &models.SupportTicket{
		InstitutionID: 1,
		StudentID:     "STU001",
		Category:      "Academic",
		Status:        "Open",
		Subject:       "Course Registration",
		Message:       "Unable to register courses.",
	}

	mock.ExpectExec(query).
		WithArgs(
			int64(1),
			ticket.StudentID,
			ticket.Category,
			ticket.Status,
			ticket.Subject,
			ticket.Message,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.CreateTicket(financialTestContext(), ticket)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateTicket_ExecError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresFinancialRepository(db)

	query := regexp.QuoteMeta(`
                INSERT INTO support_tickets
                        (institution_id,
                         student_id,
                         category,
                         status,
                         subject,
                         message)
                VALUES ($1, $2, $3, $4, $5, $6)
        `)

	ticket := &models.SupportTicket{
		InstitutionID: 1,
		StudentID:     "STU001",
		Category:      "Academic",
		Status:        "Open",
		Subject:       "Course Registration",
		Message:       "Unable to register courses.",
	}

	mock.ExpectExec(query).
		WithArgs(
			int64(1),
			ticket.StudentID,
			ticket.Category,
			ticket.Status,
			ticket.Subject,
			ticket.Message,
		).
		WillReturnError(errors.New("insert failed"))

	err = repo.CreateTicket(financialTestContext(), ticket)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "insert failed" {
		t.Fatalf("expected insert failed, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestNewPostgresUserRepository(t *testing.T) {
	repo := NewPostgresUserRepository(nil)

	if repo == nil {
		t.Fatal("expected repository, got nil")
	}

	if repo.db != nil {
		t.Fatal("expected nil db")
	}
}

func TestCreate_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	query := regexp.QuoteMeta(`
                INSERT INTO users (id, institution_id, surname, first_name, middle_name, email, phone, password_hash, role, department_id, level)
                VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);`)

	user := &models.User{
		ID:            "STU001",
		InstitutionID: 1,
		Surname:       "Doe",
		FirstName:     "John",
		MiddleName:    "A",
		Email:         "john@example.com",
		Phone:         "08012345678",
		PasswordHash:  "hashed-password",
		Role:          "student",
		DepartmentID:  2,
		Level:         300,
	}

	mock.ExpectExec(query).
		WithArgs(
			user.ID,
			user.InstitutionID,
			user.Surname,
			user.FirstName,
			user.MiddleName,
			user.Email,
			user.Phone,
			user.PasswordHash,
			user.Role,
			user.DepartmentID,
			user.Level,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCreate_ExecError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	query := regexp.QuoteMeta(`
                INSERT INTO users (id, institution_id, surname, first_name, middle_name, email, phone, password_hash, role, department_id, level)
                VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);`)

	user := &models.User{
		ID:            "STU001",
		InstitutionID: 1,
		Surname:       "Doe",
		FirstName:     "John",
		MiddleName:    "A",
		Email:         "john@example.com",
		Phone:         "08012345678",
		PasswordHash:  "hashed-password",
		Role:          "student",
		DepartmentID:  2,
		Level:         300,
	}

	mock.ExpectExec(query).
		WithArgs(
			user.ID,
			user.InstitutionID,
			user.Surname,
			user.FirstName,
			user.MiddleName,
			user.Email,
			user.Phone,
			user.PasswordHash,
			user.Role,
			user.DepartmentID,
			user.Level,
		).
		WillReturnError(errors.New("insert failed"))

	err = repo.Create(user)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestFindByID_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	query := regexp.QuoteMeta(`
                SELECT id, institution_id, surname, first_name, middle_name, email, phone, password_hash, role, is_active, department_id, level, last_login, created_at
                FROM users
                WHERE institution_id = $1 AND id = $2
                LIMIT 1;`)

	now := time.Now()
	created := now.Add(-24 * time.Hour)

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"surname",
		"first_name",
		"middle_name",
		"email",
		"phone",
		"password_hash",
		"role",
		"is_active",
		"department_id",
		"level",
		"last_login",
		"created_at",
	}).AddRow(
		"STU001",
		1,
		"Doe",
		"John",
		"A",
		"john@example.com",
		"08012345678",
		"hash",
		"student",
		true,
		2,
		300,
		now,
		created,
	)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "STU001").
		WillReturnRows(rows)

	user, err := repo.FindByID(1, "STU001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.ID != "STU001" {
		t.Fatalf("expected STU001, got %s", user.ID)
	}

	if user.DepartmentID != 2 {
		t.Fatalf("expected department 2")
	}

	if user.LastLogin.IsZero() {
		t.Fatal("expected last login to be populated")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestFindByID_NullFields(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	query := regexp.QuoteMeta(`
                SELECT id, institution_id, surname, first_name, middle_name, email, phone, password_hash, role, is_active, department_id, level, last_login, created_at
                FROM users
                WHERE institution_id = $1 AND id = $2
                LIMIT 1;`)

	created := time.Now()

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"surname",
		"first_name",
		"middle_name",
		"email",
		"phone",
		"password_hash",
		"role",
		"is_active",
		"department_id",
		"level",
		"last_login",
		"created_at",
	}).AddRow(
		"STU001",
		1,
		"Doe",
		"John",
		"A",
		"john@example.com",
		"08012345678",
		"hash",
		"student",
		true,
		nil,
		300,
		nil,
		created,
	)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "STU001").
		WillReturnRows(rows)

	user, err := repo.FindByID(1, "STU001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.DepartmentID != 0 {
		t.Fatalf("expected DepartmentID to remain 0, got %d", user.DepartmentID)
	}

	if !user.LastLogin.IsZero() {
		t.Fatal("expected zero LastLogin")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestFindByID_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	query := regexp.QuoteMeta(`
                SELECT id, institution_id, surname, first_name, middle_name, email, phone, password_hash, role, is_active, department_id, level, last_login, created_at
                FROM users
                WHERE institution_id = $1 AND id = $2
                LIMIT 1;`)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "UNKNOWN").
		WillReturnError(sql.ErrNoRows)

	_, err = repo.FindByID(1, "UNKNOWN")

	if err == nil {
		t.Fatal("expected error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestFindByID_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	query := regexp.QuoteMeta(`
                SELECT id, institution_id, surname, first_name, middle_name, email, phone, password_hash, role, is_active, department_id, level, last_login, created_at
                FROM users
                WHERE institution_id = $1 AND id = $2
                LIMIT 1;`)

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"surname",
		"first_name",
		"middle_name",
		"email",
		"phone",
		"password_hash",
		"role",
		"is_active",
		"department_id",
		"level",
		"last_login",
		"created_at",
	}).AddRow(
		"STU001",
		1,
		"Doe",
		"John",
		"A",
		"john@example.com",
		"08012345678",
		"hash",
		"student",
		true,
		"invalid_department", // should fail scanning into sql.NullInt32
		300,
		time.Now(),
		time.Now(),
	)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "STU001").
		WillReturnRows(rows)

	_, err = repo.FindByID(1, "STU001")

	if err == nil {
		t.Fatal("expected scan error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestFindByEmail_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	query := regexp.QuoteMeta(`
                SELECT id, institution_id, surname, first_name, middle_name, email, phone, password_hash, role, is_active, department_id, level, last_login, created_at
                FROM users
                WHERE institution_id = $1 AND email = $2
                LIMIT 1;`)

	now := time.Now()
	created := now.Add(-24 * time.Hour)

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"surname",
		"first_name",
		"middle_name",
		"email",
		"phone",
		"password_hash",
		"role",
		"is_active",
		"department_id",
		"level",
		"last_login",
		"created_at",
	}).AddRow(
		"STU001",
		1,
		"Doe",
		"John",
		"A",
		"john@example.com",
		"08012345678",
		"hash",
		"student",
		true,
		2,
		300,
		now,
		created,
	)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "john@example.com").
		WillReturnRows(rows)

	user, err := repo.FindByEmail(1, "john@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.Email != "john@example.com" {
		t.Fatalf("expected john@example.com, got %s", user.Email)
	}

	if user.DepartmentID != 2 {
		t.Fatalf("expected department 2, got %d", user.DepartmentID)
	}

	if user.LastLogin.IsZero() {
		t.Fatal("expected LastLogin to be populated")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestFindByEmail_NullFields(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	query := regexp.QuoteMeta(`
                SELECT id, institution_id, surname, first_name, middle_name, email, phone, password_hash, role, is_active, department_id, level, last_login, created_at
                FROM users
                WHERE institution_id = $1 AND email = $2
                LIMIT 1;`)

	created := time.Now()

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"surname",
		"first_name",
		"middle_name",
		"email",
		"phone",
		"password_hash",
		"role",
		"is_active",
		"department_id",
		"level",
		"last_login",
		"created_at",
	}).AddRow(
		"STU001",
		1,
		"Doe",
		"John",
		"A",
		"john@example.com",
		"08012345678",
		"hash",
		"student",
		true,
		nil,
		300,
		nil,
		created,
	)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "john@example.com").
		WillReturnRows(rows)

	user, err := repo.FindByEmail(1, "john@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.DepartmentID != 0 {
		t.Fatalf("expected DepartmentID 0, got %d", user.DepartmentID)
	}

	if !user.LastLogin.IsZero() {
		t.Fatal("expected zero LastLogin")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestFindByEmail_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	query := regexp.QuoteMeta(`
                SELECT id, institution_id, surname, first_name, middle_name, email, phone, password_hash, role, is_active, department_id, level, last_login, created_at
                FROM users
                WHERE institution_id = $1 AND email = $2
                LIMIT 1;`)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "missing@example.com").
		WillReturnError(sql.ErrNoRows)

	_, err = repo.FindByEmail(1, "missing@example.com")
	if err == nil {
		t.Fatal("expected error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestFindByEmail_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	query := regexp.QuoteMeta(`
                SELECT id, institution_id, surname, first_name, middle_name, email, phone, password_hash, role, is_active, department_id, level, last_login, created_at
                FROM users
                WHERE institution_id = $1 AND email = $2
                LIMIT 1;`)

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"surname",
		"first_name",
		"middle_name",
		"email",
		"phone",
		"password_hash",
		"role",
		"is_active",
		"department_id",
		"level",
		"last_login",
		"created_at",
	}).AddRow(
		"STU001",
		1,
		"Doe",
		"John",
		"A",
		"john@example.com",
		"08012345678",
		"hash",
		"student",
		true,
		"invalid_department",
		300,
		time.Now(),
		time.Now(),
	)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "john@example.com").
		WillReturnRows(rows)

	_, err = repo.FindByEmail(1, "john@example.com")
	if err == nil {
		t.Fatal("expected scan error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateLastLogin_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	query := regexp.QuoteMeta(`
UPDATE users SET last_login = CURRENT_TIMESTAMP WHERE institution_id = $1 AND id = $2;`)

	mock.ExpectExec(query).
		WithArgs(int64(1), "STU001").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.UpdateLastLogin(1, "STU001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateLastLogin_ExecError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	query := regexp.QuoteMeta(`
UPDATE users SET last_login = CURRENT_TIMESTAMP WHERE institution_id = $1 AND id = $2;`)

	mock.ExpectExec(query).
		WithArgs(int64(1), "STU001").
		WillReturnError(errors.New("update failed"))

	err = repo.UpdateLastLogin(1, "STU001")
	if err == nil {
		t.Fatal("expected error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestNewPostgresGovernanceRepository(t *testing.T) {
	repo := NewPostgresGovernanceRepository(nil)

	if repo == nil {
		t.Fatal("expected repository")
	}

	if repo.db != nil {
		t.Fatal("expected nil db")
	}
}

func TestGetApprovalStatus_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewPostgresGovernanceRepository(db)

	query := regexp.QuoteMeta(`
		SELECT
			a.id,
			a.institution_id,
			a.course_code,
			s.session_name,
			s.semester::text,
			a.current_state,
			COALESCE(a.action_by, ''),
			COALESCE(a.remarks, ''),
			a.updated_at
		FROM approvals a
		JOIN academic_sessions s
			ON s.id = a.session_id AND s.institution_id = a.institution_id
		WHERE a.institution_id = $1 AND a.course_code = $2
		ORDER BY a.updated_at DESC
		LIMIT 1;
	`)

	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"course_code",
		"session_name",
		"semester",
		"current_state",
		"action_by",
		"remarks",
		"updated_at",
	}).AddRow(
		1,
		1,
		"CSC401",
		"2025/2026",
		"First",
		models.StatusHODApproved,
		"STAFF001",
		"Approved",
		now,
	)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "CSC401").
		WillReturnRows(rows)

	approval, err := repo.GetApprovalStatus(1, "CSC401")
	if err != nil {
		t.Fatal(err)
	}

	if approval.CourseCode != "CSC401" {
		t.Fatal("wrong course")
	}

	if approval.Session != "2025/2026" {
		t.Fatal("wrong session")
	}

	if approval.Semester != "First" {
		t.Fatal("wrong semester")
	}

	if approval.CurrentState != models.StatusHODApproved {
		t.Fatal("wrong approval state")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestGetApprovalStatus_NoRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewPostgresGovernanceRepository(db)

	approvalQuery := regexp.QuoteMeta(`
		SELECT
			a.id,
			a.institution_id,
			a.course_code,
			s.session_name,
			s.semester::text,
			a.current_state,
			COALESCE(a.action_by, ''),
			COALESCE(a.remarks, ''),
			a.updated_at
		FROM approvals a
		JOIN academic_sessions s
			ON s.id = a.session_id AND s.institution_id = a.institution_id
		WHERE a.institution_id = $1 AND a.course_code = $2
		ORDER BY a.updated_at DESC
		LIMIT 1;
	`)

	mock.ExpectQuery(approvalQuery).
		WithArgs(int64(1), "CSC401").
		WillReturnError(sql.ErrNoRows)

	sessionQuery := regexp.QuoteMeta(`
		SELECT session_name, semester::text
		FROM academic_sessions
		WHERE institution_id = $1 AND is_active = true
		ORDER BY id DESC
		LIMIT 1;
	`)

	sessionRows := sqlmock.NewRows([]string{
		"session_name",
		"semester",
	}).AddRow(
		"2025/2026",
		"First",
	)

	mock.ExpectQuery(sessionQuery).
		WithArgs(int64(1)).
		WillReturnRows(sessionRows)

	approval, err := repo.GetApprovalStatus(1, "CSC401")
	if err != nil {
		t.Fatal(err)
	}

	if approval.CurrentState != models.StatusSubmitted {
		t.Fatal("expected default submitted state")
	}

	if approval.CourseCode != "CSC401" {
		t.Fatal("wrong course")
	}

	if approval.Session != "2025/2026" {
		t.Fatal("wrong session")
	}

	if approval.Semester != "First" {
		t.Fatal("wrong semester")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestGetApprovalStatus_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewPostgresGovernanceRepository(db)

	query := regexp.QuoteMeta(`
		SELECT
			a.id,
			a.institution_id,
			a.course_code,
			s.session_name,
			s.semester::text,
			a.current_state,
			COALESCE(a.action_by, ''),
			COALESCE(a.remarks, ''),
			a.updated_at
		FROM approvals a
		JOIN academic_sessions s
			ON s.id = a.session_id AND s.institution_id = a.institution_id
		WHERE a.institution_id = $1 AND a.course_code = $2
		ORDER BY a.updated_at DESC
		LIMIT 1;
	`)

	rows := sqlmock.NewRows([]string{
		"id",
		"institution_id",
		"course_code",
		"session_name",
		"semester",
		"current_state",
		"action_by",
		"remarks",
		"updated_at",
	}).AddRow(
		"invalid",
		1,
		"CSC401",
		"2025/2026",
		"First",
		models.StatusHODApproved,
		"STAFF001",
		"Approved",
		time.Now(),
	)

	mock.ExpectQuery(query).
		WithArgs(int64(1), "CSC401").
		WillReturnRows(rows)

	_, err = repo.GetApprovalStatus(1, "CSC401")
	if err == nil {
		t.Fatal("expected scan error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateApprovalState_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewPostgresGovernanceRepository(db)

	query := regexp.QuoteMeta(`
		WITH target_session AS (
			SELECT session_id
			FROM approvals
			WHERE institution_id = $1 AND course_code = $2
			ORDER BY updated_at DESC
			LIMIT 1
		),
		active_session AS (
			SELECT id AS session_id
			FROM academic_sessions
			WHERE institution_id = $1 AND is_active = true
			ORDER BY id DESC
			LIMIT 1
		),
		resolved_session AS (
			SELECT session_id FROM target_session
			UNION ALL
			SELECT session_id
			FROM active_session
			WHERE NOT EXISTS (
				SELECT 1 FROM target_session
			)
			LIMIT 1
		)
		INSERT INTO approvals (
			institution_id,
			course_code,
			session_id,
			current_state,
			action_by,
			remarks,
			updated_at
		)
		SELECT
			$1,
			$2,
			session_id,
			$3,
			$4,
			$5,
			CURRENT_TIMESTAMP
		FROM resolved_session
		ON CONFLICT (institution_id, course_code, session_id)
		DO UPDATE SET
			current_state = EXCLUDED.current_state,
			action_by = EXCLUDED.action_by,
			remarks = EXCLUDED.remarks,
			updated_at = CURRENT_TIMESTAMP;
	`)

	mock.ExpectExec(query).
		WithArgs(
			int64(1),
			"CSC401",
			models.StatusHODApproved,
			"STAFF001",
			"Approved",
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.UpdateApprovalState(
		1,
		"CSC401",
		models.StatusHODApproved,
		"STAFF001",
		"Approved",
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateApprovalState_ExecError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewPostgresGovernanceRepository(db)

	query := regexp.QuoteMeta(`
		WITH target_session AS (
			SELECT session_id
			FROM approvals
			WHERE institution_id = $1 AND course_code = $2
			ORDER BY updated_at DESC
			LIMIT 1
		),
		active_session AS (
			SELECT id AS session_id
			FROM academic_sessions
			WHERE institution_id = $1 AND is_active = true
			ORDER BY id DESC
			LIMIT 1
		),
		resolved_session AS (
			SELECT session_id FROM target_session
			UNION ALL
			SELECT session_id
			FROM active_session
			WHERE NOT EXISTS (
				SELECT 1 FROM target_session
			)
			LIMIT 1
		)
		INSERT INTO approvals (
			institution_id,
			course_code,
			session_id,
			current_state,
			action_by,
			remarks,
			updated_at
		)
		SELECT
			$1,
			$2,
			session_id,
			$3,
			$4,
			$5,
			CURRENT_TIMESTAMP
		FROM resolved_session
		ON CONFLICT (institution_id, course_code, session_id)
		DO UPDATE SET
			current_state = EXCLUDED.current_state,
			action_by = EXCLUDED.action_by,
			remarks = EXCLUDED.remarks,
			updated_at = CURRENT_TIMESTAMP;
	`)

	mock.ExpectExec(query).
		WithArgs(
			int64(1),
			"CSC401",
			models.StatusHODApproved,
			"STAFF001",
			"Approved",
		).
		WillReturnError(errors.New("exec failed"))

	err = repo.UpdateApprovalState(
		1,
		"CSC401",
		models.StatusHODApproved,
		"STAFF001",
		"Approved",
	)

	if err == nil {
		t.Fatal("expected error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
