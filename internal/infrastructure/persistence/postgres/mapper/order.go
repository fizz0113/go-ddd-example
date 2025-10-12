package mapper

import (
	"github.com/ian0113/go-ddd-example/internal/domain/common"
	"github.com/ian0113/go-ddd-example/internal/domain/order"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/persistence/postgres/model"
)

func ToOrderModel(o *order.Order) model.OrderModel {
	items := make([]model.OrderItemModel, len(o.Items))
	for i, item := range o.Items {
		items[i] = model.OrderItemModel{
			ID:       item.ProductID,
			OrderID:  o.ID,
			Currency: string(item.Price.Currency),
			Price:    item.Price.Amount,
			Quantity: item.Quantity,
		}
	}
	return model.OrderModel{
		ID:         o.ID,
		CustomerID: o.CustomerID,
		Currency:   string(o.Total.Currency),
		Total:      o.Total.Amount,
		Status:     string(o.Status),
		CreatedAt:  o.CreatedAt,
		UpdatedAt:  o.UpdatedAt,
		Items:      items,
	}
}

func ToOrderEntity(m *model.OrderModel) *order.Order {
	items := make([]order.OrderItem, len(m.Items))
	for i, item := range m.Items {
		items[i] = order.OrderItem{
			ProductID: item.ID,
			Quantity:  item.Quantity,
			Price:     common.Money{Currency: common.MoneyCurrency(item.Currency), Amount: item.Price},
		}
	}
	return &order.Order{
		ID:         m.ID,
		CustomerID: m.CustomerID,
		Items:      items,
		Total:      common.Money{Currency: common.MoneyCurrency(m.Currency), Amount: m.Total},
		Status:     order.OrderStatus(m.Status),
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
}
