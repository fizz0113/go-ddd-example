package postgres

import (
	"github.com/ian0113/go-ddd-example/internal/domain/order"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/persistence/postgres/mapper"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) GetByID(id string) (*order.Order, error) {
	var m model.OrderModel
	if err := r.db.Preload("Items").Where("id = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	return mapper.ToOrderEntity(&m), nil
}

func (r *OrderRepository) Create(o *order.Order) error {
	m := mapper.ToOrderModel(o)
	return r.db.Create(&m).Error
}

func (r *OrderRepository) Update(o *order.Order) error {
	m := mapper.ToOrderModel(o)
	return r.db.Session(&gorm.Session{FullSaveAssociations: true}).Save(&m).Error
}
