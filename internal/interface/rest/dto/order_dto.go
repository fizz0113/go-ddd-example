package dto

type CreateOrderRequest struct {
	CustomerID string `json:"customer_id" binding:"required"`
}

type CreateOrderResponse struct {
	OrderID string `json:"order_id"`
}

type GetOrderResponse struct {
	OrderID    string              `json:"order_id"`
	CustomerID string              `json:"customer_id"`
	Items      []OrderItemResponse `json:"items"`
	Total      MoneyDTO            `json:"total"`
	Status     string              `json:"status"`
	CreatedAt  string              `json:"created_at"`
	UpdatedAt  string              `json:"updated_at"`
}

type OrderItemRequest struct {
	ProductID string  `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
}

type OrderItemResponse struct {
	ProductID string   `json:"product_id"`
	Quantity  int      `json:"quantity"`
	Price     MoneyDTO `json:"price"`
}

type CheckoutOrderRequest struct {
	Currency string `json:"currency"`
}
