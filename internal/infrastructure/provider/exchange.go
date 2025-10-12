package provider

import (
	"errors"

	"github.com/ian0113/go-ddd-example/internal/domain/common"
)

type ExchangeProvider struct{}

func NewExchangeProvider() *ExchangeProvider {
	return &ExchangeProvider{}
}

func getCurrentExchangeRate(currency common.MoneyCurrency) (float64, error) {
	switch currency {
	case common.MoneyCurrencyUSD:
		return 1, nil
	case common.MoneyCurrencyTWD:
		return 30, nil
	}
	return -1, errors.New("failed to get current exchange rate")
}

func (*ExchangeProvider) GetRate(from, to common.MoneyCurrency) (float64, error) {
	fromRate, err := getCurrentExchangeRate(from)
	if err != nil {
		return fromRate, err
	}
	toRate, err := getCurrentExchangeRate(to)
	if err != nil {
		return toRate, err
	}
	return toRate / fromRate, nil
}
