package provider

import "github.com/ian0113/go-ddd-example/internal/domain/common"

type PaymentProvider struct {
}

func NewPaymentProvider() *PaymentProvider {
	return &PaymentProvider{}
}

func (*PaymentProvider) Charge(orderID string, total common.Money) error {
	return nil
}
