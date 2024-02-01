package payment

import (
	"github.com/ian0113/go-ddd-example/internal/domain/common"
)

type Repository interface {
	GetByID(id string) (*Payment, error)
	Create(payment *Payment) error
	Update(payment *Payment) error
}

type PaymentProvider interface {
	Charge(orderID string, total common.Money) error
}

type Service struct {
	repo            Repository
	paymentProvider PaymentProvider
}

func NewService(repo Repository, paymentProvider PaymentProvider) *Service {
	return &Service{
		repo:            repo,
		paymentProvider: paymentProvider,
	}
}

func (s *Service) GetPayment(id string) (*Payment, error) {
	return s.repo.GetByID(id)
}

func (s *Service) RequestPay(orderID string, total common.Money) (*Payment, error) {
	payment := NewPayment(orderID, total)
	payment.MarkAsPending()
	return payment, s.repo.Create(payment)
}

func (s *Service) CompletePay(id string) (*Payment, error) {
	payment, err := s.repo.GetByID(id)
	if err != nil {
		return payment, err
	}
	err = s.paymentProvider.Charge(payment.OrderID, payment.Total)
	if err != nil {
		payment.MarkAsFailed(err.Error())
	} else {
		payment.MarkAsSuccess()
	}
	return payment, s.repo.Create(payment)
}
