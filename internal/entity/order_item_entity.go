package entity

import (
	"time"

	"github.com/google/uuid"
)

type OrderItem struct {
	ID        uuid.UUID `gorm:"type:char(36);primaryKey"`
	OrderID   uuid.UUID `gorm:"type:char(36);not null;index"`
	ProductID uuid.UUID `gorm:"type:char(36);not null"`
	Quantity  int64     `gorm:"type:bigint;not null"`
	Price     float64   `gorm:"type:double;not null"`
	CreatedAt time.Time `gorm:"type:datetime(3)"`
	UpdatedAt time.Time `gorm:"type:datetime(3)"`
}

func (OrderItem) TableName() string {
	return "order_items"
}
