package notification

import (
	"context"
	"time"
)

type Channel string

const (
	ChannelEmail Channel = "email"
	ChannelSMS   Channel = "sms"
)

type Delivery struct {
	ID            int64
	InstitutionID int64
	Channel       Channel
	Recipient     string
	Payload       []byte
	Attempts      int
	MaxAttempts   int
}

type Message struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type PayloadCipher interface {
	Encrypt([]byte) ([]byte, error)
	Decrypt([]byte) ([]byte, error)
}

type Sender interface {
	Send(ctx context.Context, recipient, subject, body string) error
}

type DeliveryRepository interface {
	ClaimNext(ctx context.Context) (*Delivery, error)
	MarkSent(ctx context.Context, deliveryID int64) error
	RecordFailure(ctx context.Context, deliveryID int64, cause error, retryAfter time.Duration) error
}

type EmailQueue interface {
	EnqueueEmail(institutionID int64, recipient, subject, body string, maxAttempts int) error
}
