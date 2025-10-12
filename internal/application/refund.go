package application

import (
	"context"

	"github.com/ian0113/go-ddd-example/internal/application/event"
	"github.com/ian0113/go-ddd-example/internal/domain/common"
	"github.com/ian0113/go-ddd-example/internal/domain/refund"
)

type RefundApp struct {
	ctx                 context.Context
	eventRefundProducer event.RabbitmqProducer
	refundService       *refund.Service
}

func NewRefundApp(
	ctx context.Context,
	eventRefundProducer event.RabbitmqProducer,
	refundSvc *refund.Service,
) *RefundApp {
	app := &RefundApp{
		ctx:                 ctx,
		eventRefundProducer: eventRefundProducer,
		refundService:       refundSvc,
	}
	return app
}

func (app *RefundApp) GetRefund(id string) (*refund.Refund, error) {
	return app.refundService.GetRefund(id)
}

func (app *RefundApp) RequestRefund(orderID string, total common.Money, reason string) (*refund.Refund, error) {
	refund, err := app.refundService.RequestRefund(orderID, total, reason)
	if err != nil {
		return refund, err
	}
	m := map[string]interface{}{
		"order_id": refund.OrderID,
	}
	_ = app.eventRefundProducer.Publish("RefundApp_RequestRefund", m)
	return refund, nil
}

func (app *RefundApp) CompleteRefund(id string) (*refund.Refund, error) {
	refund, err := app.refundService.CompleteRefund(id)
	if err != nil {
		return refund, err
	}
	m := map[string]interface{}{
		"order_id": refund.OrderID,
	}
	_ = app.eventRefundProducer.Publish("RefundApp_CompleteRefund", m)
	return refund, nil
}
