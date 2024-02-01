package refund

import (
	"errors"

	"github.com/ian0113/go-ddd-example/internal/domain/common"
)

type Repository interface {
	GetByID(id string) (*Refund, error)
	Create(refund *Refund) error
	Update(refund *Refund) error
}

type RefundProvider interface {
	ValidateRefund(refund *Refund) error
	ExecuteRefund(refund *Refund) error
}

type Service struct {
	repo           Repository
	refundProvider RefundProvider
}

func NewService(repo Repository, paymentProvider RefundProvider) *Service {
	return &Service{
		repo:           repo,
		refundProvider: paymentProvider,
	}
}

func (s *Service) GetRefund(id string) (*Refund, error) {
	return s.repo.GetByID(id)
}

func (s *Service) RequestRefund(orderID string, total common.Money, reason string) (*Refund, error) {
	refund := NewRefund(orderID, total, reason)
	err := s.refundProvider.ValidateRefund(refund)
	if err != nil {
		refund.MarkAsRejected(err.Error())
	} else {
		refund.MarkAsApproved()
	}
	return refund, s.repo.Create(refund)
}

func (s *Service) CompleteRefund(id string) (*Refund, error) {
	refund, err := s.repo.GetByID(id)
	if err != nil {
		return refund, err
	}
	if refund.Status != RefundStatusApproved {
		return refund, errors.New("refund must be APPROVED before completion")
	}
	err = s.refundProvider.ExecuteRefund(refund)
	if err != nil {
		refund.MarkAsFailed(err.Error())
	} else {
		refund.MarkAsCompleted()
	}
	return refund, s.repo.Update(refund)
}
