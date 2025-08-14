package entity

import (
	"time"

	"github.com/google/uuid"
)

type CartItem struct {
	ID        uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
	CartID    uuid.UUID `gorm:"type:char(36);not null" json:"cart_id"`
	ProductID uuid.UUID `gorm:"type:char(36);not null" json:"product_id"`
	Quantity  int       `gorm:"not null" json:"quantity"`
	Price     float64   `gorm:"not null" json:"price"`
	CreatedAt time.Time `gorm:"type:timestamp;not null;column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"type:timestamp;not null;column:updated_at;autoUpdateTime" json:"updated_at"`
	Cart      Cart      `gorm:"foreignKey:CartID" json:"cart"`
}

func (CartItem) TableName() string {
	return "cart_items"
}
