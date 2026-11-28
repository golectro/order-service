package repository

import (
	"github.com/golectro/order-service/internal/entity"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type CartRepository struct {
	Repository[entity.Cart]
	Log *logrus.Logger
}

func NewCartRepository(log *logrus.Logger) *CartRepository {
	return &CartRepository{
		Log: log,
	}
}

func (c *CartRepository) GetByUserID(db *gorm.DB, userID uuid.UUID) (*entity.Cart, error) {
	var cart entity.Cart
	if err := db.Preload("CartItems").Where("user_id = ?", userID).Where("status = ?", entity.CartStatusActive).First(&cart).Error; err != nil {
		c.Log.WithError(err).Error("Failed to get cart by user ID")
		return nil, err
	}
	if cart.ID == uuid.Nil {
		c.Log.Warn("No cart found for user ID: ", userID)
		return nil, nil
	}
	return &cart, nil
}

func (c *CartRepository) GetByUserIDAndCartID(db *gorm.DB, userID, cartID uuid.UUID) (*entity.Cart, error) {
	var cart entity.Cart
	if err := db.Preload("CartItems").Where("user_id = ?", userID).Where("id = ?", cartID).Where("status = ?", entity.CartStatusActive).First(&cart).Error; err != nil {
		c.Log.WithError(err).Error("Failed to get cart by user ID and cart ID")
		return nil, err
	}
	if cart.ID == uuid.Nil {
		c.Log.Warn("No cart found for user ID: ", userID, " and cart ID: ", cartID)
		return nil, nil
	}
	return &cart, nil
}

func (c *CartRepository) GetItemsByCartID(db *gorm.DB, cartID uuid.UUID) ([]entity.CartItem, error) {
	var items []entity.CartItem
	if err := db.Where("cart_id = ?", cartID).Find(&items).Error; err != nil {
		c.Log.WithError(err).Error("Failed to get items by cart ID")
		return nil, err
	}
	return items, nil
}

func (c *CartRepository) GetItemByID(db *gorm.DB, itemID uuid.UUID) (*entity.CartItem, error) {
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

func (c *CartRepository) ClearCart(db *gorm.DB, cartID uuid.UUID) error {
	if err := db.Model(&entity.Cart{ID: cartID}).Update("status", entity.CartStatusCheckedOut).Error; err != nil {
		c.Log.WithError(err).Error("Failed to clear cart")
		return err
	}
	c.Log.Info("Cart cleared successfully for cart ID: ", cartID)
	return nil
}
