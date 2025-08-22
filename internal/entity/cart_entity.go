package entity

import (
	"time"

	"github.com/google/uuid"
)

type CartStatus string

const (
	CartStatusActive     CartStatus = "ACTIVE"
	CartStatusCheckedOut CartStatus = "CHECKED_OUT"
	CartStatusAbandoned  CartStatus = "ABANDONED"
	CartStatusExpired    CartStatus = "EXPIRED"
)

type Cart struct {
	ID        uuid.UUID  `gorm:"type:char(36);primaryKey" json:"id"`
	UserID    uuid.UUID  `gorm:"type:char(36);not null" json:"user_id"`
	Status    CartStatus `gorm:"type:varchar(20);not null" json:"status"`
	CreatedAt time.Time  `gorm:"type:timestamp;not null;column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"type:timestamp;not null;column:updated_at;autoUpdateTime" json:"updated_at"`
	CartItems []CartItem `gorm:"foreignKey:CartID" json:"cart_items"`
}

func (Cart) TableName() string {
	return "carts"
}
