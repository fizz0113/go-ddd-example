package model

import (
	"time"

	"gorm.io/gorm"
)

type PaymentModel struct {
	ID           string `gorm:"primaryKey"`
	OrderID      string
	Currency     string  // Money.Currency
	Total        float64 // 單位用 cents / smallest unit 儲存
	Status       string
	FailedReason string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}
