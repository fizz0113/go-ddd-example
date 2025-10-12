package dto

type RequestRefundRequest struct {
	OrderID  string  `json:"order_id" binding:"required"`
	Amount   float64 `json:"amount" binding:"required"`
	Currency string  `json:"currency" binding:"required"`
	Reason   string  `json:"reason"`
}

type RequestRefundResponse struct {
	RefundID string   `json:"refund_id"`
	OrderID  string   `json:"order_id"`
	Status   string   `json:"status"`
	Amount   MoneyDTO `json:"amount"`
	Reason   string   `json:"reason"`
}

type CompleteRefundResponse struct {
	RefundID string `json:"refund_id"`
	Status   string `json:"status"`
}
