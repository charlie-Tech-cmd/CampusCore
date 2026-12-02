package notification

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"sync"
	"time"
)

type Worker struct {
	repository DeliveryRepository
	senders    map[Channel]Sender
	cipher     PayloadCipher
	workers    int
	retryDelay time.Duration
	pollEvery  time.Duration
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	startOnce  sync.Once
	stopOnce   sync.Once
}

func NewWorker(_ int) *Worker {
	return &Worker{
		workers:    4,
		retryDelay: time.Second,
		pollEvery:  500 * time.Millisecond,
		senders:    make(map[Channel]Sender),
	}
}

func (w *Worker) Configure(
	repository DeliveryRepository,
	senders map[Channel]Sender,
	cipher PayloadCipher,
	workers int,
	retryDelay time.Duration,
) error {
	if repository == nil {
		return errors.New("notification delivery repository is required")
	}
	if len(senders) > 0 && cipher == nil {
		return errors.New("notification payload cipher is required")
	}
	if workers <= 0 || retryDelay <= 0 {
		return errors.New("notification worker settings are invalid")
	}
	w.repository = repository
	w.cipher = cipher
	w.senders = make(map[Channel]Sender, len(senders))
	for channel, sender := range senders {
		if channel != ChannelEmail && channel != ChannelSMS {
			return errors.New("unsupported notification channel")
		}
		if sender == nil {
			return errors.New("notification sender cannot be nil")
		}
		w.senders[channel] = sender
	}
	w.workers = workers
	w.retryDelay = retryDelay
	return nil
}

func (w *Worker) Start() {
	w.startOnce.Do(func() {
		if w.repository == nil {
			log.Print("notification worker not started: delivery repository is not configured")
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		w.cancel = cancel
		for i := 0; i < w.workers; i++ {
			w.wg.Add(1)
			go w.run(ctx)
		}
	})
}

func (w *Worker) run(ctx context.Context) {
	defer w.wg.Done()
	ticker := time.NewTicker(w.pollEvery)
	defer ticker.Stop()

	for {
		delivery, err := w.repository.ClaimNext(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("claim notification delivery failed: %v", err)
		} else if delivery != nil {
			w.deliver(ctx, delivery)
			continue
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *Worker) deliver(ctx context.Context, delivery *Delivery) {
	sender := w.senders[delivery.Channel]
	var err error
	if sender == nil {
		err = errors.New("notification channel has no configured sender")
	} else {
		plaintext, decryptErr := w.cipher.Decrypt(delivery.Payload)
		if decryptErr != nil {
			err = decryptErr
		} else {
			var message Message
			if decodeErr := json.Unmarshal(plaintext, &message); decodeErr != nil {
				err = errors.New("notification payload is invalid")
			} else {
				sendCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
				err = sender.Send(sendCtx, delivery.Recipient, message.Subject, message.Body)
				cancel()
			}
		}
	}

	if err == nil {
		if updateErr := w.repository.MarkSent(ctx, delivery.ID); updateErr != nil {
			log.Printf("mark notification delivery %d sent failed: %v", delivery.ID, updateErr)
		}
		return
	}

	if updateErr := w.repository.RecordFailure(
		ctx,
		delivery.ID,
		err,
		w.retryDelay*time.Duration(1<<min(delivery.Attempts, 8)),
	); updateErr != nil {
		log.Printf("record notification delivery %d failure failed: %v", delivery.ID, updateErr)
	}
}

func (w *Worker) Stop(ctx context.Context) {
	w.stopOnce.Do(func() {
		if w.cancel != nil {
			w.cancel()
		}
		finished := make(chan struct{})
		go func() {
			w.wg.Wait()
			close(finished)
		}()
		select {
		case <-finished:
		case <-ctx.Done():
			log.Printf("notification worker shutdown timed out: %v", ctx.Err())
		}
	})
}
