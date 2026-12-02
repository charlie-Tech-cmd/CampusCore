package models

import "time"

type InvoiceStatus string

const (
	InvoicePending InvoiceStatus = "pending"
	InvoicePaid    InvoiceStatus = "paid"
	InvoiceExpired InvoiceStatus = "expired"
	InvoiceVoided  InvoiceStatus = "voided"
)

type Invoice struct {
	ID            int   `json:"id"`
	InstitutionID int64 `json:"-"`

	InvoiceNumber string `json:"invoice_number"`

	OwnerID string `json:"owner_id"`

	OwnerType string `json:"owner_type"`

	FeeType string `json:"fee_type"`

	Session string `json:"session"`

	Amount float64 `json:"amount"`

	Status InvoiceStatus `json:"status"`

	DueDate time.Time `json:"due_date"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`
}

type BillingRepository interface {
	CreateInvoice(
		invoice *Invoice,
	) error

	FindInvoiceByID(
		institutionID int64,
		id int,
	) (*Invoice, error)

	FindOwnerInvoices(
		institutionID int64,
		ownerID string,
		ownerType string,
	) ([]Invoice, error)

	UpdateInvoice(
		invoice *Invoice,
	) error

	MarkInvoicePaid(
		institutionID int64,
		id int,
	) error

	FindInvoiceByNumber(
		institutionID int64,
		invoiceNumber string,
	) (*Invoice, error)

	FindInvoicesByOwner(
		institutionID int64,
		ownerID string,
		ownerType string,
	) ([]Invoice, error)

	FindOutstandingInvoices(
		institutionID int64,
		ownerID string,
		ownerType string,
	) ([]Invoice, error)
}
