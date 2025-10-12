package rest

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ian0113/go-ddd-example/internal/domain/common"
	"github.com/ian0113/go-ddd-example/internal/domain/order"
	"github.com/ian0113/go-ddd-example/internal/interface/rest/dto"
)

func (h *Handler) CreateOrder(c *gin.Context) {
	var req dto.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	o, err := h.orderApp.CreateOrder(req.CustomerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := dto.CreateOrderResponse{
		OrderID: o.ID,
	}
	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	o, err := h.orderApp.GetOrder(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	items := make([]dto.OrderItemResponse, 0)
	for _, i := range o.Items {
		items = append(items, dto.OrderItemResponse{
			ProductID: i.ProductID,
			Quantity:  i.Quantity,
			Price: dto.MoneyDTO{
				Amount:   i.Price.Amount,
				Currency: string(i.Price.Currency),
			},
		})
	}

	resp := dto.GetOrderResponse{
		OrderID:    o.ID,
		CustomerID: o.CustomerID,
		Items:      items,
		Total: dto.MoneyDTO{
			Amount:   o.Total.Amount,
			Currency: string(o.Total.Currency),
		},
		Status:    string(o.Status),
		CreatedAt: o.CreatedAt.Format(time.RFC3339),
		UpdatedAt: o.UpdatedAt.Format(time.RFC3339),
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) AddOrderItem(c *gin.Context) {
	orderID := c.Param("id")

	var req dto.OrderItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item := order.OrderItem{
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
		Price: common.Money{
			Currency: common.MoneyCurrency(req.Currency),
			Amount:   req.Amount,
		},
	}

	err := h.orderApp.AddOrderItem(orderID, item)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) ClearOrderItem(c *gin.Context) {
	orderID := c.Param("id")

	err := h.orderApp.ClearOrderItem(orderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) CancelOrder(c *gin.Context) {
	orderID := c.Param("id")

	order, err := h.orderApp.CancelOrder(orderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id": order.ID,
		"status":   order.Status,
	})
}

func (h *Handler) CheckoutOrder(c *gin.Context) {
	orderID := c.Param("id")

	var req dto.CheckoutOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.orderApp.CheckoutOrder(orderID, common.MoneyCurrency(req.Currency))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id": order.ID,
		"status":   order.Status,
	})
}
