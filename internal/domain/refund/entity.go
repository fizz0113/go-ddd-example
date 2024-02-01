package refund

import (
	"time"

	"github.com/google/uuid"
	"github.com/ian0113/go-ddd-example/internal/domain/common"
)

type RefundStatus string

const (
	RefundStatusInitiated RefundStatus = "INITIATED"
	RefundStatusPending   RefundStatus = "PENDING"
	RefundStatusApproved  RefundStatus = "APPROVED"
	RefundStatusFailed    RefundStatus = "FAILED"
	RefundStatusRejected  RefundStatus = "REJECTED"
	RefundStatusCompleted RefundStatus = "COMPLETED"
)

type Refund struct {
	ID             string
	OrderID        string
	Total          common.Money
	Reason         string
	Status         RefundStatus
	RejectedReason string
	FailedReason   string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewRefund(orderID string, total common.Money, reson string) *Refund {
	return &Refund{
		ID:           uuid.NewString(),
		OrderID:      orderID,
		Total:        total,
		Reason:       reson,
		Status:       RefundStatusInitiated,
		FailedReason: "",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

func (r *Refund) MarkAsApproved() {
	r.Status = RefundStatusApproved
	r.UpdatedAt = time.Now()
}

func (r *Refund) MarkAsRejected(reason string) {
	r.Status = RefundStatusRejected
	r.RejectedReason = reason
	r.UpdatedAt = time.Now()
}

func (r *Refund) MarkAsFailed(reason string) {
	r.Status = RefundStatusFailed
	r.FailedReason = reason
	r.UpdatedAt = time.Now()
}

func (r *Refund) MarkAsCompleted() {
	r.Status = RefundStatusCompleted
	r.UpdatedAt = time.Now()
}
