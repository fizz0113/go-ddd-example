package application

import (
	"context"

	"github.com/ian0113/go-ddd-example/internal/application/event"
	"github.com/ian0113/go-ddd-example/internal/domain/common"
	"github.com/ian0113/go-ddd-example/internal/domain/order"
)

type OrderApp struct {
	ctx                context.Context
	eventOrderProducer event.RabbitmqProducer
	orderService       *order.Service
}

func NewOrderApp(
	ctx context.Context,
	eventOrderProducer event.RabbitmqProducer,
	orderSvc *order.Service,
) *OrderApp {
	app := &OrderApp{
		ctx:                ctx,
		eventOrderProducer: eventOrderProducer,
		orderService:       orderSvc,
	}
	return app
}

func (app *OrderApp) CreateOrder(customerID string) (*order.Order, error) {
	return app.orderService.CreateOrder(customerID)
}

func (app *OrderApp) GetOrder(id string) (*order.Order, error) {
	return app.orderService.GetOrder(id)
}

func (app *OrderApp) AddOrderItem(id string, orderItem order.OrderItem) error {
	return app.orderService.AddOrderItem(id, orderItem)
}

func (app *OrderApp) DeleteOrderItem(id string, orderItem order.OrderItem) error {
	return app.orderService.DeleteOrderItem(id, orderItem)
}

func (app *OrderApp) ClearOrderItem(id string) error {
	return app.orderService.ClearOrderItem(id)
}

func (app *OrderApp) CancelOrder(id string) (*order.Order, error) {
	return app.orderService.CancelOrder(id)
}

func (app *OrderApp) CheckoutOrder(id string, currency common.MoneyCurrency) (*order.Order, error) {
	return app.orderService.CheckoutOrder(id, currency)
}

func (app *OrderApp) PayOrder(id string) (*order.Order, error) {
	return app.orderService.PayOrder(id)
}

func (app *OrderApp) RefundOrder(id string) (*order.Order, error) {
	return app.orderService.RefundOrder(id)
}
