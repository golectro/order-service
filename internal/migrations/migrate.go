package migrations

import (
	"golectro-order/internal/entity"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&entity.Cart{}, &entity.CartItem{}, &entity.Order{}, &entity.OrderItem{}, &entity.Shipment{})
}
