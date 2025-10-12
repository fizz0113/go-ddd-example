package application

import (
	"context"

	"github.com/ian0113/go-ddd-example/internal/application/event"
	"github.com/ian0113/go-ddd-example/internal/domain/common"
	"github.com/ian0113/go-ddd-example/internal/domain/payment"
)

type PaymentApp struct {
	ctx                  context.Context
	eventPaymentProducer event.RabbitmqProducer
	paymentService       *payment.Service
}

func NewPaymentApp(
	ctx context.Context,
	eventPaymentProducer event.RabbitmqProducer,
	paymentSvc *payment.Service,
) *PaymentApp {
	app := &PaymentApp{
		ctx:                  ctx,
		eventPaymentProducer: eventPaymentProducer,
		paymentService:       paymentSvc,
	}
	return app
}

func (app *PaymentApp) GetPayment(id string) (*payment.Payment, error) {
	return app.paymentService.GetPayment(id)
}

func (app *PaymentApp) RequestPay(orderID string, total common.Money) (*payment.Payment, error) {
	payment, err := app.paymentService.RequestPay(orderID, total)
	if err != nil {
		return payment, err
	}
	m := map[string]interface{}{
		"order_id": orderID,
	}
	_ = app.eventPaymentProducer.Publish("PaymentApp_RequestPay", m)
	return payment, nil
}

func (app *PaymentApp) CompletePay(orderID string, total common.Money) (*payment.Payment, error) {
	payment, err := app.paymentService.RequestPay(orderID, total)
	if err != nil {
		return payment, err
	}
	m := map[string]interface{}{
		"order_id": orderID,
	}
	_ = app.eventPaymentProducer.Publish("PaymentApp_CompletePay", m)
	return payment, nil
}
