package repository

import (
	"golectro-order/internal/entity"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type OrderRepository struct {
	Repository[entity.Order]
	Log *logrus.Logger
}

func NewOrderRepository(log *logrus.Logger) *OrderRepository {
	return &OrderRepository{
		Log: log,
	}
}

func (o *OrderRepository) GetByUserID(db *gorm.DB, userID uuid.UUID) ([]entity.Order, error) {
	var orders []entity.Order
	if err := db.Preload("OrderItems").Where("user_id = ?", userID).Find(&orders).Error; err != nil {
		o.Log.Error("Failed to get orders by user ID: ", err)
		return nil, err
	}
	if len(orders) == 0 {
		o.Log.Warn("No orders found for user ID: ", userID)
		return nil, nil
	}
	return orders, nil
}

func (o *OrderRepository) GetByID(db *gorm.DB, id uuid.UUID) (*entity.Order, error) {
	var order entity.Order
	if err := db.Preload("OrderItems").First(&order, "id = ?", id).Error; err != nil {
		o.Log.Error("Failed to get order by ID: ", err)
		return nil, err
	}
	return &order, nil
}
