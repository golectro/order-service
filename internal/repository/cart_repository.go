package repository

import (
	"golectro-order/internal/entity"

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
	if err := db.Preload("CartItems").Where("user_id = ?", userID).First(&cart).Error; err != nil {
		c.Log.Error("Failed to get cart by user ID: ", err)
		return nil, err
	}
	if cart.ID == uuid.Nil {
		c.Log.Warn("No cart found for user ID: ", userID)
		return nil, nil
	}
	return &cart, nil
}
