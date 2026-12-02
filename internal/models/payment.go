package models

import "time"

type PaymentProviderConfig struct {
	InstitutionID int64
	ProviderID    string
	Environment   string
	Enabled       bool
	Currencies    []string
	Methods       []string
	UpdatedBy     string
	UpdatedAt     time.Time
}

type PaymentAttempt struct {
	ID                    int64
	InstitutionID         int64
	ProviderID            string
	InvoiceNumber         string
	StudentID             string
	Reference             string
	IdempotencyKey        string
	AmountMinor           int64
	Currency              string
	FeeType               string
	Session               string
	Status                string
	CheckoutURL           string
	ProviderTransactionID string
	CreatedAt             time.Time
	UpdatedAt             time.Time
}
