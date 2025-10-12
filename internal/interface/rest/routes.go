package rest

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, h *Handler) {
	api := r.Group("/api/v1")

	// Order Routes
	api.POST("/orders", h.CreateOrder)
	api.GET("/orders/:id", h.GetOrder)
	api.POST("/orders/:id/items", h.AddOrderItem)
	api.DELETE("/orders/:id/items", h.ClearOrderItem)
	api.POST("/orders/:id/checkout", h.CheckoutOrder)
	api.POST("/orders/:id/cancel", h.CancelOrder)

	// Payment Routes
	api.POST("/payments", h.RequestPay)
	api.GET("/payments/:id", h.GetPayment)

	// Refund Routes
	api.POST("/refunds", h.RequestRefund)
	api.GET("/refunds/:id", h.GetRefund)
}
