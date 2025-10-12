package rest

import "github.com/ian0113/go-ddd-example/internal/application"

type Handler struct {
	orderApp   *application.OrderApp
	paymentApp *application.PaymentApp
	refundApp  *application.RefundApp
}

func NewHandler(
	orderApp *application.OrderApp,
	paymentApp *application.PaymentApp,
	refundApp *application.RefundApp,
) *Handler {
	return &Handler{
		orderApp:   orderApp,
		paymentApp: paymentApp,
		refundApp:  refundApp,
	}
}
