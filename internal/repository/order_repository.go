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

func (o *OrderRepository) CreateOrder(db *gorm.DB, order *entity.Order) (*entity.Order, error) {
	if err := db.Create(order).Error; err != nil {
		o.Log.Error("Failed to create order: ", err)
		return nil, err
	}
	return order, nil
}

func (o *OrderRepository) GetByID(db *gorm.DB, id uuid.UUID) (*entity.Order, error) {
	var order entity.Order
	if err := db.Preload("OrderItems").First(&order, "id = ?", id).Error; err != nil {
		o.Log.Error("Failed to get order by ID: ", err)
		return nil, err
	}
	return &order, nil
}

func (o *OrderRepository) CreateOrderWithShipment(db *gorm.DB, order *entity.Order, shipment *entity.Shipment) (*entity.Order, error) {
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}

		shipment.OrderID = order.ID
		if err := tx.Create(shipment).Error; err != nil {
			return err
		}

		order.Shipment = *shipment

		return nil
	}); err != nil {
		o.Log.Error("Failed to create order with shipment: ", err)
		return nil, err
	}

	return order, nil
}
