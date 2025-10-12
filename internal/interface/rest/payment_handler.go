package rest

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ian0113/go-ddd-example/internal/domain/common"
	"github.com/ian0113/go-ddd-example/internal/interface/rest/dto"
)

func (h *Handler) GetPayment(c *gin.Context) {
	id := c.Param("id")

	p, err := h.paymentApp.GetPayment(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	resp := dto.PayResponse{
		PaymentID: p.ID,
		OrderID:   p.OrderID,
		Status:    string(p.Status),
		Amount: dto.MoneyDTO{
			Amount:   p.Total.Amount,
			Currency: string(p.Total.Currency),
		},
		CreatedAt: p.CreatedAt.Format(time.RFC3339),
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) RequestPay(c *gin.Context) {
	var req dto.PayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	money := common.Money{
		Amount:   req.Amount,
		Currency: common.MoneyCurrency(req.Currency),
	}

	payment, err := h.paymentApp.RequestPay(req.OrderID, money)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := dto.PayResponse{
		PaymentID: payment.ID,
		OrderID:   payment.OrderID,
		Status:    string(payment.Status),
		Amount: dto.MoneyDTO{
			Amount:   payment.Total.Amount,
			Currency: string(payment.Total.Currency),
		},
		CreatedAt: payment.CreatedAt.Format(time.RFC3339),
	}

	c.JSON(http.StatusCreated, resp)
}
