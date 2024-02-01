package payment

import (
	"time"

	"github.com/google/uuid"
	"github.com/ian0113/go-ddd-example/internal/domain/common"
)

type PaymentStatus string

const (
	PaymentStatusInitiated PaymentStatus = "INITIATED"
	PaymentStatusPending   PaymentStatus = "PENDING"
	PaymentStatusSuccess   PaymentStatus = "SUCCESS"
	PaymentStatusFailed    PaymentStatus = "FAILED"
)

type Payment struct {
	ID           string
	OrderID      string
	Total        common.Money
	Status       PaymentStatus
	FailedReason string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewPayment(orderID string, total common.Money) *Payment {
	return &Payment{
		ID:           uuid.NewString(),
		OrderID:      orderID,
		Total:        total,
		Status:       PaymentStatusInitiated,
		FailedReason: "",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

func (p *Payment) MarkAsPending() {
	p.Status = PaymentStatusPending
	p.UpdatedAt = time.Now()
}

func (p *Payment) MarkAsSuccess() {
	p.Status = PaymentStatusSuccess
	p.UpdatedAt = time.Now()
}

func (p *Payment) MarkAsFailed(reason string) {
	p.Status = PaymentStatusFailed
	p.FailedReason = reason
	p.UpdatedAt = time.Now()
}
