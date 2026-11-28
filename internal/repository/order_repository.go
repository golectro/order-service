package repository

import (
	"github.com/golectro/order-service/internal/entity"
	"time"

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

// PaidStatuses are the Xendit invoice statuses that mean the order has been paid.
var PaidStatuses = []entity.OrderStatus{entity.OrderStatusPaid, "SETTLED"}

// UpdateStatusUnlessPaid sets the status and invoice of an order that is not paid yet, in one conditional UPDATE,
// and reports whether it changed the row. A paid order is never changed by a later or repeated payment event.
func (o *OrderRepository) UpdateStatusUnlessPaid(db *gorm.DB, id uuid.UUID, status entity.OrderStatus, invoiceID *uuid.UUID) (bool, error) {
	result := db.Model(&entity.Order{}).
		Where("id = ? AND status NOT IN ?", id, PaidStatuses).
		Updates(map[string]any{"status": status, "invoice_id": invoiceID, "updated_at": time.Now()})
	if result.Error != nil {
		o.Log.Error("Failed to update order status: ", result.Error)
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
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
