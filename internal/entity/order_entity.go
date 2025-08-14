package entity

import (
	"time"

	"github.com/google/uuid"
)

type Order struct {
	ID          uuid.UUID   `gorm:"type:char(36);primaryKey" json:"id"`
	UserID      uuid.UUID   `gorm:"type:char(36);not null" json:"user_id"`
	Status      string      `gorm:"type:varchar(20);not null" json:"status"`
	TotalAmount float64     `gorm:"type:double;not null" json:"total_amount"`
	InvoiceID   uuid.UUID   `gorm:"type:char(36);not null" json:"invoice_id"`
	CreatedAt   time.Time   `gorm:"type:timestamp;not null;column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time   `gorm:"type:timestamp;not null;column:updated_at;autoUpdateTime" json:"updated_at"`
	OrderItems  []OrderItem `gorm:"foreignKey:OrderID" json:"order_items"`
	Shipment    Shipment    `gorm:"foreignKey:OrderID" json:"shipment"`
}

func (Order) TableName() string {
	return "orders"
}
