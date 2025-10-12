package model

import (
	"time"

	"gorm.io/gorm"
)

type OrderItemModel struct {
	ID        string `gorm:"primaryKey"`
	OrderID   string
	Currency  string
	Price     float64
	Quantity  int
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type OrderModel struct {
	ID         string `gorm:"primaryKey"`
	CustomerID string
	Currency   string  // Money.Currency
	Total      float64 // 單位用 cents / smallest unit 儲存
	Status     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt   `gorm:"index"`
	Items      []OrderItemModel `gorm:"foreignKey:OrderID"`
}
