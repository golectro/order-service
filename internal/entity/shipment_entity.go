package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Shipment struct {
	ID             uuid.UUID      `gorm:"type:char(36);primaryKey" json:"id"`
	OrderID        uuid.UUID      `gorm:"type:char(36);not null;index" json:"order_id"`
	Address        datatypes.JSON `gorm:"type:json;not null" json:"address"`
	TrackingNumber *string        `gorm:"type:varchar(50);unique" json:"tracking_number"`
	Status         string         `gorm:"type:varchar(20);not null" json:"status"`
	ShippedAt      *time.Time     `gorm:"type:datetime(3)" json:"shipped_at"`
	DeliveredAt    *time.Time     `gorm:"type:datetime(3)" json:"delivered_at"`
	CreatedAt      time.Time      `gorm:"type:timestamp;not null;column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"type:timestamp;not null;column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (Shipment) TableName() string {
	return "shipments"
}
