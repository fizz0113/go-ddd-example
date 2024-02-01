package order

import (
	"errors"

	"github.com/ian0113/go-ddd-example/internal/domain/common"
)

type Repository interface {
	GetByID(id string) (*Order, error)
	Create(order *Order) error
	Update(order *Order) error
}

type ExchangeProvider interface {
	GetRate(from, to common.MoneyCurrency) (float64, error)
}

type Service struct {
	repo             Repository
	exchangeProvider ExchangeProvider
}

func NewService(repo Repository, exchangeProvider ExchangeProvider) *Service {
	return &Service{
		repo:             repo,
		exchangeProvider: exchangeProvider,
	}
}

func (s *Service) CreateOrder(customerID string) (*Order, error) {
	order := NewOrder(customerID)
	return order, s.repo.Create(order)
}

func (s *Service) GetOrder(id string) (*Order, error) {
	return s.repo.GetByID(id)
}

func (s *Service) AddOrderItem(id string, orderItem OrderItem) error {
	order, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if order.Status == OrderStatusCanceled ||
		order.Status == OrderStatusPaid ||
		order.Status == OrderStatusRefunded {
		return errors.New("failed to modify canceled/paid/refunded order")
	}
	order.AddItem(orderItem)
	return s.repo.Update(order)
}

func (s *Service) DeleteOrderItem(id string, orderItem OrderItem) error {
	order, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if order.Status == OrderStatusCanceled ||
		order.Status == OrderStatusPaid ||
		order.Status == OrderStatusRefunded {
		return errors.New("failed to modify canceled/paid/refunded order")
	}
	order.DeleteItem(orderItem)
	return s.repo.Update(order)
}

func (s *Service) ClearOrderItem(id string) error {
	order, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if order.Status == OrderStatusCanceled ||
		order.Status == OrderStatusPaid ||
		order.Status == OrderStatusRefunded {
		return errors.New("failed to modify canceled/paid/refunded order")
	}
	order.ClearItems()
	return s.repo.Update(order)
}

func (s *Service) CancelOrder(id string) (*Order, error) {
	order, err := s.repo.GetByID(id)
	if err != nil {
		return order, err
	}
	if order.Status == OrderStatusCanceled ||
		order.Status == OrderStatusPaid ||
		order.Status == OrderStatusRefunded {
		return order, errors.New("failed to modify canceled/paid/refunded order")
	}
	order.MarkAsCanceled()
	return order, s.repo.Update(order)
}

func (s *Service) CheckoutOrder(id string, currency common.MoneyCurrency) (*Order, error) {
	order, err := s.repo.GetByID(id)
	if err != nil {
		return order, err
	}
	if order.Status == OrderStatusCanceled ||
		order.Status == OrderStatusPaid ||
		order.Status == OrderStatusRefunded {
		return order, errors.New("failed to modify canceled/paid/refunded order")
	}
	err = order.CalculateTotal(currency, s.exchangeProvider)
	if err != nil {
		return order, err
	}
	order.MarkAsPending()
	return order, s.repo.Update(order)
}

func (s *Service) PayOrder(id string) (*Order, error) {
	order, err := s.repo.GetByID(id)
	if err != nil {
		return order, err
	}
	if order.Status != OrderStatusPending {
		return order, errors.New("failed to modify not pending order")
	}
	order.MarkAsPaid()
	return order, s.repo.Update(order)
}

func (s *Service) RefundOrder(id string) (*Order, error) {
	order, err := s.repo.GetByID(id)
	if err != nil {
		return order, err
	}
	if order.Status != OrderStatusPaid {
		return order, errors.New("failed to modify not paid order")
	}
	order.MarkAsRefunded()
	return order, s.repo.Update(order)
}
