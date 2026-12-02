package payments

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"time"
)

var (
	ErrUnsupportedOperation = errors.New("payment provider does not support this operation")
	ErrUnsupportedEvent     = errors.New("payment provider webhook event is not supported")
)

type Status string

const (
	StatusInitializing Status = "initializing"
	StatusPending      Status = "pending"
	StatusSuccessful   Status = "successful"
	StatusFailed       Status = "failed"
	StatusCancelled    Status = "cancelled"
	StatusRefunding    Status = "refunding"
	StatusRefunded     Status = "refunded"
)

type Credentials map[string]string

type Capabilities struct {
	Currencies       []string `json:"currencies"`
	PaymentMethods   []string `json:"payment_methods"`
	SupportsRefunds  bool     `json:"supports_refunds"`
	SupportsWebhooks bool     `json:"supports_webhooks"`
}

type ProviderInfo struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Capabilities Capabilities `json:"capabilities"`
}

type InitializeRequest struct {
	Reference      string
	IdempotencyKey string
	AmountMinor    int64
	Currency       string
	Email          string
	CallbackURL    string
	PaymentMethods []string
	Metadata       map[string]any
}

type Checkout struct {
	Reference   string
	CheckoutURL string
	AccessCode  string
}

type Transaction struct {
	Reference             string
	ProviderTransactionID string
	AmountMinor           int64
	Currency              string
	Status                Status
	PaymentMethod         string
	PaidAt                time.Time
}

type WebhookRequest struct {
	Headers http.Header
	Body    []byte
}

type WebhookEvent struct {
	ID        string
	Reference string
	Status    Status
}

type RefundRequest struct {
	Reference             string
	ProviderTransactionID string
	AmountMinor           int64
	IdempotencyKey        string
}

type Refund struct {
	Reference string
	Status    Status
}

type Provider interface {
	ID() string
	Name() string
	Capabilities() Capabilities
	ValidateConfiguration(ctx context.Context, environment string, credentials Credentials) error
	CheckAvailability(ctx context.Context, credentials Credentials) error
	InitializePayment(ctx context.Context, credentials Credentials, request InitializeRequest) (*Checkout, error)
	VerifyPayment(ctx context.Context, credentials Credentials, reference string) (*Transaction, error)
	RetrieveTransaction(ctx context.Context, credentials Credentials, transactionID string) (*Transaction, error)
	ProcessWebhook(ctx context.Context, credentials Credentials, request WebhookRequest) (*WebhookEvent, error)
	RefundPayment(ctx context.Context, credentials Credentials, request RefundRequest) (*Refund, error)
}

type Registry struct {
	providers map[string]Provider
}

func NewRegistry(providers ...Provider) (*Registry, error) {
	registry := &Registry{providers: make(map[string]Provider, len(providers))}
	for _, provider := range providers {
		if provider == nil || provider.ID() == "" {
			return nil, errors.New("payment provider and provider ID are required")
		}
		if _, exists := registry.providers[provider.ID()]; exists {
			return nil, errors.New("duplicate payment provider ID")
		}
		registry.providers[provider.ID()] = provider
	}
	return registry, nil
}

func (r *Registry) Provider(id string) (Provider, bool) {
	provider, ok := r.providers[id]
	return provider, ok
}

func (r *Registry) Providers() []ProviderInfo {
	providers := make([]ProviderInfo, 0, len(r.providers))
	for _, provider := range r.providers {
		providers = append(providers, ProviderInfo{
			ID:           provider.ID(),
			Name:         provider.Name(),
			Capabilities: provider.Capabilities(),
		})
	}
	sort.Slice(providers, func(i, j int) bool {
		return providers[i].ID < providers[j].ID
	})
	return providers
}
