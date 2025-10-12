package model

import (
	"time"

	"github.com/ian0113/go-ddd-example/internal/domain/common"
	"github.com/ian0113/go-ddd-example/internal/domain/refund"
	"gorm.io/gorm"
)

type RefundModel struct {
	ID             string `gorm:"primaryKey"`
	OrderID        string
	Currency       string  // Money.Currency
	Total          float64 // 單位用 cents / smallest unit 儲存
	Reason         string
	Status         string
	RejectedReason string
	FailedReason   string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt `gorm:"index"`
}

func ToRefundModel(r *refund.Refund) RefundModel {
	return RefundModel{
		ID:             r.ID,
		OrderID:        r.OrderID,
		Currency:       string(r.Total.Currency),
		Total:          r.Total.Amount,
		Reason:         r.Reason,
		Status:         string(r.Status),
		RejectedReason: r.RejectedReason,
		FailedReason:   r.FailedReason,
		CreatedAt:      r.CreatedAt,
		UpdatedAt:      r.UpdatedAt,
	}
}

func ToRefundEntity(m *RefundModel) *refund.Refund {
	return &refund.Refund{
		ID:             m.ID,
		OrderID:        m.OrderID,
		Total:          common.Money{Currency: common.MoneyCurrency(m.Currency), Amount: m.Total},
		Reason:         m.Reason,
		Status:         refund.RefundStatus(m.Status),
		RejectedReason: m.RejectedReason,
		FailedReason:   m.FailedReason,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}
