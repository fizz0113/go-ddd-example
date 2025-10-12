package mapper

import (
	"github.com/ian0113/go-ddd-example/internal/domain/common"
	"github.com/ian0113/go-ddd-example/internal/domain/payment"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/persistence/postgres/model"
)

func ToPaymentModel(p *payment.Payment) model.PaymentModel {
	return model.PaymentModel{
		ID:           p.ID,
		OrderID:      p.OrderID,
		Currency:     string(p.Total.Currency),
		Total:        p.Total.Amount,
		Status:       string(p.Status),
		FailedReason: p.FailedReason,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
}

func ToPaymentEntity(m *model.PaymentModel) *payment.Payment {
	return &payment.Payment{
		ID:           m.ID,
		OrderID:      m.OrderID,
		Total:        common.Money{Currency: common.MoneyCurrency(m.Currency), Amount: m.Total},
		Status:       payment.PaymentStatus(m.Status),
		FailedReason: m.FailedReason,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}
