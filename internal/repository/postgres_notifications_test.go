package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"campuscore/internal/models"
	"campuscore/internal/notification"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestNotificationCreateAndQueuePersistsEncryptedDelivery(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cipher, err := notification.NewAESGCMCipher([]byte("12345678901234567890123456789012"))
	if err != nil {
		t.Fatal(err)
	}
	repo := NewPostgresNotificationRepository(db, cipher)
	now := time.Now()

	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO notifications").
		WithArgs(int64(1), "STU001", "Title", "Message", models.NotificationPayment).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(7, now))
	mock.ExpectQuery("SELECT c.channel").
		WithArgs(int64(1), 7).
		WillReturnRows(sqlmock.NewRows([]string{"channel", "recipient", "subject", "body"}).
			AddRow("email", "student@example.edu", "Title", "Message"))
	mock.ExpectExec("INSERT INTO notification_deliveries").
		WithArgs(int64(1), 7, "STU001", "email", "student@example.edu", sqlmock.AnyArg(), 4).
		WillReturnResult(sqlmock.NewResult(9, 1))
	mock.ExpectCommit()

	n := &models.Notification{
		InstitutionID: 1,
		UserID:        "STU001",
		Title:         "Title",
		Message:       "Message",
		Type:          models.NotificationPayment,
	}
	if err := repo.CreateAndQueue(n, 4); err != nil {
		t.Fatal(err)
	}
	if n.ID != 7 || !n.CreatedAt.Equal(now) {
		t.Fatalf("notification was not populated: %+v", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestNotificationClaimNextReturnsEncryptedDelivery(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewPostgresNotificationRepository(db)
	payload := []byte{1, 2, 3}
	mock.ExpectQuery("WITH candidate AS").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "institution_id", "channel", "recipient", "encrypted_payload", "attempts", "max_attempts",
		}).AddRow(4, 1, "email", "student@example.edu", payload, 1, 4))

	delivery, err := repo.ClaimNext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if delivery.ID != 4 || delivery.Channel != notification.ChannelEmail ||
		string(delivery.Payload) != string(payload) {
		t.Fatalf("unexpected delivery: %+v", delivery)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestNotificationRecordFailureUpdatesRetryState(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewPostgresNotificationRepository(db)
	mock.ExpectExec("UPDATE notification_deliveries").
		WithArgs(int64(4), int64(5_000_000), "temporary failure").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.RecordFailure(context.Background(), 4, errors.New("temporary failure"), 5*time.Second); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
