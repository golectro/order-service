package entity

import (
	"time"

	"github.com/google/uuid"
)

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "PENDING"
	OrderStatusPaid       OrderStatus = "PAID"
	OrderStatusFailed     OrderStatus = "FAILED"
	OrderStatusCancelled  OrderStatus = "CANCELLED"
	OrderStatusProcessing OrderStatus = "PROCESSING"
	OrderStatusShipped    OrderStatus = "SHIPPED"
	OrderStatusDelivered  OrderStatus = "DELIVERED"
	OrderStatusReturned   OrderStatus = "RETURNED"
	OrderStatusRefunded   OrderStatus = "REFUNDED"
)

type Order struct {
	ID          uuid.UUID   `gorm:"type:char(36);primaryKey" json:"id"`
	UserID      uuid.UUID   `gorm:"type:char(36);not null" json:"user_id"`
	Status      OrderStatus `gorm:"type:varchar(20);not null" json:"status"`
	TotalAmount float64     `gorm:"type:double;not null" json:"total_amount"`
	InvoiceID   *uuid.UUID  `gorm:"type:char(36)" json:"invoice_id,omitempty"`
	CreatedAt   time.Time   `gorm:"type:timestamp;not null;column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time   `gorm:"type:timestamp;not null;column:updated_at;autoUpdateTime" json:"updated_at"`
	OrderItems  []OrderItem `gorm:"foreignKey:OrderID" json:"order_items"`
	Shipment    Shipment    `gorm:"foreignKey:OrderID" json:"shipment"`
}

func (Order) TableName() string {
	return "orders"
}
