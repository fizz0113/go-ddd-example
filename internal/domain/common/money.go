package common

type MoneyCurrency string

const (
	MoneyCurrencyUSD MoneyCurrency = "USD"
	MoneyCurrencyTWD MoneyCurrency = "TWD"
)

type Money struct {
	Currency MoneyCurrency
	Amount   float64
}

func (m *Money) Add(n float64) {
	m.Amount += n
}

func (m *Money) Subtract(n float64) {
	m.Amount -= n
}
