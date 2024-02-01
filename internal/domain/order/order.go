package order

import (
	"time"

	"github.com/google/uuid"
	"github.com/ian0113/go-ddd-example/internal/domain/common"
)

type OrderStatus string

const (
	OrderStatusInitiated OrderStatus = "INITIATED"
	OrderStatusPending   OrderStatus = "PENDING"
	OrderStatusPaid      OrderStatus = "PAID"
	OrderStatusCanceled  OrderStatus = "CANCELED"
	OrderStatusRefunded  OrderStatus = "REFUNDED"
)

type OrderItem struct {
	ProductID string
	Quantity  int
	Price     common.Money
}

type Order struct {
	ID         string
	CustomerID string
	Items      []OrderItem
	Total      common.Money
	Status     OrderStatus
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func NewOrder(customerID string) *Order {
	return &Order{
		ID:         uuid.NewString(),
		CustomerID: customerID,
		Items:      []OrderItem{},
		Total:      common.Money{Currency: common.MoneyCurrencyUSD, Amount: 0},
		Status:     OrderStatusInitiated,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}

func (o *Order) FindItem(productID string) int {
	for i, v := range o.Items {
		if v.ProductID == productID {
			return i
		}
	}
	return -1
}

func (o *Order) AddItem(item OrderItem) {
	idx := o.FindItem(item.ProductID)
	if idx != -1 {
		o.Items[idx].Quantity += item.Quantity
	} else {
		o.Items = append(o.Items, item)
	}
	o.UpdatedAt = time.Now()
}

func (o *Order) DeleteItem(item OrderItem) {
	idx := o.FindItem(item.ProductID)
	if idx != -1 {
		o.Items[idx].Quantity -= item.Quantity
		if o.Items[idx].Quantity <= 0 {
			o.Items = append(o.Items[:idx], o.Items[idx+1:]...)
		}
		o.UpdatedAt = time.Now()
	}
}

func (o *Order) ClearItems() {
	o.Items = o.Items[:0]
}

func (o *Order) CalculateTotal(currency common.MoneyCurrency, exchangeProvider ExchangeProvider) error {
	o.Total.Currency = currency
	o.Total.Amount = 0
	for _, item := range o.Items {
		rate, err := exchangeProvider.GetRate(item.Price.Currency, o.Total.Currency)
		if err != nil {
			return err
		}
		amount := item.Price.Amount * float64(item.Quantity) * rate
		o.Total.Add(amount)
	}
	o.UpdatedAt = time.Now()
	return nil
}

func (o *Order) MarkAsInitiated() {
	o.ID = uuid.NewString()
	o.Status = OrderStatusInitiated
	o.CreatedAt = time.Now()
	o.UpdatedAt = time.Now()
}

func (o *Order) MarkAsPaid() {
	o.Status = OrderStatusPaid
	o.UpdatedAt = time.Now()
}

func (o *Order) MarkAsRefunded() {
	o.Status = OrderStatusRefunded
	o.UpdatedAt = time.Now()
}

func (o *Order) MarkAsCanceled() {
	o.Status = OrderStatusCanceled
	o.UpdatedAt = time.Now()
}

func (o *Order) MarkAsPending() {
	o.Status = OrderStatusPending
	o.UpdatedAt = time.Now()
}
