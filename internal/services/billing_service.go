package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"campuscore/internal/models"
)

type BillingService struct {
	repo models.BillingRepository
}

func NewBillingService(
	repo models.BillingRepository,
) *BillingService {

	return &BillingService{
		repo: repo,
	}
}

// CreateInvoice creates a new invoice.
func (s *BillingService) GenerateInvoice(
	institutionID int64,
	ownerID string,
	ownerType string,
	feeType string,
	session string,
	amount float64,
	dueDate time.Time,
) error {
	if institutionID <= 0 {
		return errors.New("institution ID is required")
	}

	ownerID = strings.TrimSpace(ownerID)
	ownerType = strings.TrimSpace(strings.ToLower(ownerType))
	feeType = strings.TrimSpace(strings.ToLower(feeType))
	session = strings.TrimSpace(session)

	switch {

	case ownerID == "":
		return errors.New("owner ID is required")

	case ownerType == "":
		return errors.New("owner type is required")

	case feeType == "":
		return errors.New("fee type is required")

	case session == "":
		return errors.New("session is required")

	case amount <= 0:
		return errors.New("amount must be greater than zero")
	}

	invoiceNumber := s.generateInvoiceNumber()
	invoice := &models.Invoice{
		InstitutionID: institutionID,
		InvoiceNumber: invoiceNumber,

		OwnerID:   ownerID,
		OwnerType: ownerType,
		FeeType:   feeType,
		Session:   session,
		Amount:    amount,

		Status: models.InvoicePending,

		DueDate:   dueDate,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	return s.repo.CreateInvoice(invoice)
}

func (s *BillingService) generateInvoiceNumber() string {
	return fmt.Sprintf(
		"INV-%d-%06d",
		time.Now().Year(),
		time.Now().Unix()%1000000,
	)
}

func (s *BillingService) GetInvoiceByNumber(
	institutionID int64,
	invoiceNumber string,
) (*models.Invoice, error) {
	if institutionID <= 0 {
		return nil, errors.New("institution ID is required")
	}

	invoiceNumber = strings.TrimSpace(invoiceNumber)

	if invoiceNumber == "" {
		return nil, errors.New("invoice number is required")
	}

	return s.repo.FindInvoiceByNumber(institutionID, invoiceNumber)
}

func (s *BillingService) GetOwnerInvoices(
	institutionID int64,
	ownerID string,
	ownerType string,
) ([]models.Invoice, error) {
	if institutionID <= 0 {
		return nil, errors.New("institution ID is required")
	}

	ownerID = strings.TrimSpace(ownerID)
	ownerType = strings.TrimSpace(strings.ToLower(ownerType))

	if ownerID == "" {
		return nil, errors.New("owner ID is required")
	}

	if ownerType == "" {
		return nil, errors.New("owner type is required")
	}

	return s.repo.FindInvoicesByOwner(
		institutionID,
		ownerID,
		ownerType,
	)
}

func (s *BillingService) GetOutstandingInvoices(
	institutionID int64,
	ownerID string,
	ownerType string,
) ([]models.Invoice, error) {
	if institutionID <= 0 {
		return nil, errors.New("institution ID is required")
	}

	ownerID = strings.TrimSpace(ownerID)
	ownerType = strings.TrimSpace(strings.ToLower(ownerType))

	if ownerID == "" {
		return nil, errors.New("owner ID is required")
	}

	if ownerType == "" {
		return nil, errors.New("owner type is required")
	}

	return s.repo.FindOutstandingInvoices(
		institutionID,
		ownerID,
		ownerType,
	)
}
