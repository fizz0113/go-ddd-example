package postgres

import (
	"github.com/ian0113/go-ddd-example/internal/domain/payment"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/persistence/postgres/mapper"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
)

type PaymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) GetByID(id string) (*payment.Payment, error) {
	var m model.PaymentModel
	if err := r.db.First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return mapper.ToPaymentEntity(&m), nil
}

func (r *PaymentRepository) GetByOrderID(orderID string) (*payment.Payment, error) {
	var m model.PaymentModel
	if err := r.db.First(&m, "order_id = ?", orderID).Error; err != nil {
		return nil, err
	}
	return mapper.ToPaymentEntity(&m), nil
}

func (r *PaymentRepository) Create(p *payment.Payment) error {
	m := mapper.ToPaymentModel(p)
	return r.db.Create(&m).Error
}

func (r *PaymentRepository) Update(p *payment.Payment) error {
	m := mapper.ToPaymentModel(p)
	return r.db.Save(&m).Error
}
