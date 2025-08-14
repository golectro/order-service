package entity

import (
	"time"

	"github.com/google/uuid"
)

type Cart struct {
	ID        uuid.UUID  `gorm:"type:char(36);primaryKey" json:"id"`
	UserID    uuid.UUID  `gorm:"type:char(36);not null" json:"user_id"`
	Status    string     `gorm:"type:varchar(20);not null" json:"status"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	CartItems []CartItem `gorm:"foreignKey:CartID" json:"cart_items"`
}

func (Cart) TableName() string {
	return "carts"
}
