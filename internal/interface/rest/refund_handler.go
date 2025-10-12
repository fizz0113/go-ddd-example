package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ian0113/go-ddd-example/internal/domain/common"
	"github.com/ian0113/go-ddd-example/internal/interface/rest/dto"
)

func (h *Handler) GetRefund(c *gin.Context) {
	id := c.Param("id")

	r, err := h.refundApp.GetRefund(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	resp := dto.RequestRefundResponse{
		RefundID: r.ID,
		OrderID:  r.OrderID,
		Status:   string(r.Status),
		Reason:   r.Reason,
		Amount: dto.MoneyDTO{
			Amount:   r.Total.Amount,
			Currency: string(r.Total.Currency),
		},
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) RequestRefund(c *gin.Context) {
	var req dto.RequestRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	money := common.Money{
		Currency: common.MoneyCurrency(req.Currency),
		Amount:   req.Amount,
	}

	r, err := h.refundApp.RequestRefund(req.OrderID, money, req.Reason)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := dto.RequestRefundResponse{
		RefundID: r.ID,
		OrderID:  r.OrderID,
		Status:   string(r.Status),
		Reason:   r.Reason,
		Amount: dto.MoneyDTO{
			Amount:   r.Total.Amount,
			Currency: string(r.Total.Currency),
		},
	}

	c.JSON(http.StatusCreated, resp)
}
