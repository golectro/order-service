package entity

import (
	"time"

	"github.com/google/uuid"
)

type Shipment struct {
	ID             uuid.UUID  `gorm:"type:char(36);primaryKey"`
	OrderID        uuid.UUID  `gorm:"type:char(36);not null;index"`
	Address        string     `gorm:"type:varchar(255);not null"`
	TrackingNumber *string    `gorm:"type:varchar(50)"`
	Status         string     `gorm:"type:varchar(20);not null"`
	ShippedAt      *time.Time `gorm:"type:datetime(3)"`
	DeliveredAt    *time.Time `gorm:"type:datetime(3)"`
	CreatedAt      time.Time  `gorm:"type:datetime(3)"`
	UpdatedAt      time.Time  `gorm:"type:datetime(3)"`
}

func (Shipment) TableName() string {
	return "shipments"
}
