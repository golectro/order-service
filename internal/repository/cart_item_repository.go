package repository

import (
	"github.com/golectro/order-service/internal/entity"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type CartItemRepository struct {
	Repository[entity.Cart]
	Log *logrus.Logger
}

func NewCartItemRepository(log *logrus.Logger) *CartItemRepository {
	return &CartItemRepository{
		Log: log,
	}
}

func (c *CartItemRepository) GetItemByID(db *gorm.DB, itemID uuid.UUID) (*entity.CartItem, error) {
	var item entity.CartItem
	if err := db.Where("id = ?", itemID).First(&item).Error; err != nil {
		c.Log.WithError(err).Error("Failed to get cart item by ID")
		return nil, err
	}
	if item.ID == uuid.Nil {
		c.Log.Warn("No cart item found for item ID: ", itemID)
		return nil, nil
	}
	return &item, nil
}

func (c *CartItemRepository) Update(db *gorm.DB, item *entity.CartItem) error {
	if err := db.Save(item).Error; err != nil {
		c.Log.WithError(err).Error("Failed to update cart item: ", item.ID)
		return err
	}
	return nil
}

func (c *CartItemRepository) DeleteCartItem(db *gorm.DB, itemID uuid.UUID) error {
	if err := db.Delete(&entity.CartItem{}, "id = ?", itemID).Error; err != nil {
		c.Log.WithError(err).Error("Failed to delete cart item: ", itemID)
		return err
	}
	return nil
}
