package mapper

import (
	"github.com/ian0113/go-ddd-example/internal/domain/common"
	"github.com/ian0113/go-ddd-example/internal/domain/refund"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/persistence/postgres/model"
)

func ToRefundModel(r *refund.Refund) model.RefundModel {
	return model.RefundModel{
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

func ToRefundEntity(m *model.RefundModel) *refund.Refund {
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
