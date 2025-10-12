package provider

import "github.com/ian0113/go-ddd-example/internal/domain/refund"

type RefundProvider struct {
}

func NewRefundProvider() *RefundProvider {
	return &RefundProvider{}
}

func (*RefundProvider) ValidateRefund(refund *refund.Refund) error {
	return nil
}

func (*RefundProvider) ExecuteRefund(refund *refund.Refund) error {
	return nil
}
