package entity

import (
	"time"

	"github.com/google/uuid"
)

type Order struct {
	ID          uuid.UUID   `gorm:"type:char(36);primaryKey"`
	UserID      uuid.UUID   `gorm:"type:char(36);not null"`
	Status      string      `gorm:"type:varchar(20);not null"`
	TotalAmount float64     `gorm:"type:double;not null"`
	InvoiceID   uuid.UUID   `gorm:"type:char(36);not null"`
	CreatedAt   time.Time   `gorm:"type:datetime(3)"`
	UpdatedAt   time.Time   `gorm:"type:datetime(3)"`
	OrderItems  []OrderItem `gorm:"foreignKey:OrderID"`
	Shipment    Shipment    `gorm:"foreignKey:OrderID"`
}

func (Order) TableName() string {
	return "orders"
}
