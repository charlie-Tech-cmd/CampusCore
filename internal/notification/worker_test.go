package notification

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

type deliveryRepositoryStub struct {
	sent      int
	failures  int
	lastError string
	retry     time.Duration
}

func (s *deliveryRepositoryStub) ClaimNext(context.Context) (*Delivery, error) {
	return nil, nil
}

func (s *deliveryRepositoryStub) MarkSent(context.Context, int64) error {
	s.sent++
	return nil
}

func (s *deliveryRepositoryStub) RecordFailure(_ context.Context, _ int64, cause error, retry time.Duration) error {
	s.failures++
	s.lastError = cause.Error()
	s.retry = retry
	return nil
}

type senderStub struct {
	err   error
	calls int
}

func (s *senderStub) Send(context.Context, string, string, string) error {
	s.calls++
	return s.err
}

func TestWorkerRecordsFailureForRetry(t *testing.T) {
	repo := &deliveryRepositoryStub{}
	sender := &senderStub{err: errors.New("temporary failure")}
	cipher, err := NewAESGCMCipher([]byte("12345678901234567890123456789012"))
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(Message{Subject: "Subject", Body: "Body"})
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := cipher.Encrypt(payload)
	if err != nil {
		t.Fatal(err)
	}
	worker := NewWorker(1)
	if err := worker.Configure(repo, map[Channel]Sender{ChannelEmail: sender}, cipher, 1, time.Second); err != nil {
		t.Fatal(err)
	}

	worker.deliver(context.Background(), &Delivery{
		ID:       7,
		Channel:  ChannelEmail,
		Payload:  encrypted,
		Attempts: 1,
	})

	if sender.calls != 1 || repo.failures != 1 || repo.sent != 0 {
		t.Fatalf("sender calls=%d failures=%d sent=%d", sender.calls, repo.failures, repo.sent)
	}
	if repo.retry != 2*time.Second || repo.lastError != "temporary failure" {
		t.Fatalf("retry=%s error=%q", repo.retry, repo.lastError)
	}
}

func TestWorkerMarksSuccessfulDelivery(t *testing.T) {
	repo := &deliveryRepositoryStub{}
	sender := &senderStub{}
	cipher, err := NewAESGCMCipher([]byte("12345678901234567890123456789012"))
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(Message{Subject: "Subject", Body: "Body"})
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := cipher.Encrypt(payload)
	if err != nil {
		t.Fatal(err)
	}
	worker := NewWorker(1)
	if err := worker.Configure(repo, map[Channel]Sender{ChannelEmail: sender}, cipher, 1, time.Second); err != nil {
		t.Fatal(err)
	}

	worker.deliver(context.Background(), &Delivery{ID: 8, Channel: ChannelEmail, Payload: encrypted})

	if repo.sent != 1 || repo.failures != 0 {
		t.Fatalf("sent=%d failures=%d", repo.sent, repo.failures)
	}
}
