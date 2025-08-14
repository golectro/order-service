package entity

import (
	"time"

	"github.com/google/uuid"
)

type OrderItem struct {
	ID        uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
	OrderID   uuid.UUID `gorm:"type:char(36);not null;index" json:"order_id"`
	ProductID uuid.UUID `gorm:"type:char(36);not null" json:"product_id"`
	Quantity  int64     `gorm:"type:bigint;not null" json:"quantity"`
	Price     float64   `gorm:"type:double;not null" json:"price"`
	CreatedAt time.Time `gorm:"type:timestamp;not null;column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"type:timestamp;not null;column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (OrderItem) TableName() string {
	return "order_items"
}
