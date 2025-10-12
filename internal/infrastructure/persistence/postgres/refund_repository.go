package postgres

import (
	"github.com/ian0113/go-ddd-example/internal/domain/refund"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/persistence/postgres/mapper"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
)

type RefundRepository struct {
	db *gorm.DB
}

func NewRefundRepository(db *gorm.DB) *RefundRepository {
	return &RefundRepository{db: db}
}

func (r *RefundRepository) GetByID(id string) (*refund.Refund, error) {
	var m model.RefundModel
	if err := r.db.First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return mapper.ToRefundEntity(&m), nil
}

func (r *RefundRepository) GetByOrderID(orderID string) (*refund.Refund, error) {
	var m model.RefundModel
	if err := r.db.First(&m, "order_id = ?", orderID).Error; err != nil {
		return nil, err
	}
	return mapper.ToRefundEntity(&m), nil
}

func (r *RefundRepository) Create(ref *refund.Refund) error {
	m := mapper.ToRefundModel(ref)
	return r.db.Create(&m).Error
}

func (r *RefundRepository) Update(ref *refund.Refund) error {
	m := mapper.ToRefundModel(ref)
	return r.db.Save(&m).Error
}
