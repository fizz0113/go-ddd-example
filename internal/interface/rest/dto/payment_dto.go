package dto

type PayRequest struct {
	OrderID  string  `json:"order_id" binding:"required"`
	Amount   float64 `json:"amount" binding:"required"`
	Currency string  `json:"currency" binding:"required"`
}

type PayResponse struct {
	PaymentID string   `json:"payment_id"`
	OrderID   string   `json:"order_id"`
	Status    string   `json:"status"`
	Amount    MoneyDTO `json:"amount"`
	CreatedAt string   `json:"created_at"`
}
