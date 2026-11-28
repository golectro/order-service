package usecase

import (
	"context"
	"github.com/golectro/order-service/internal/constants"
	"github.com/golectro/order-service/internal/model"
	"github.com/golectro/order-service/internal/repository"
	"github.com/golectro/order-service/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type CartItemUsecase struct {
	DB                 *gorm.DB
	Log                *logrus.Logger
	Validate           *validator.Validate
	CartItemRepository *repository.CartItemRepository
}

func NewCartItemUsecase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, cartItemRepository *repository.CartItemRepository) *CartItemUsecase {
	return &CartItemUsecase{
		DB:                 db,
		Log:                log,
		Validate:           validate,
		CartItemRepository: cartItemRepository,
	}
}

func (u *CartItemUsecase) GetCartItemByID(ctx context.Context, itemID uuid.UUID) (*model.CartItem, error) {
	cartItem, err := u.CartItemRepository.GetItemByID(u.DB.WithContext(ctx), itemID)
	if err != nil {
		u.Log.WithError(err).Error("Failed to get cart item by ID: ", itemID)
		return nil, utils.WrapMessageAsError(constants.ItemRetrievalFailed)
	}

	if cartItem == nil {
		u.Log.Warn("No cart item found for item ID: ", itemID)
		return nil, utils.WrapMessageAsError(constants.ItemNotFound)
	}

	convertedCartItem := &model.CartItem{
		ID:        cartItem.ID,
		CartID:    cartItem.CartID,
		ProductID: cartItem.ProductID,
		Quantity:  cartItem.Quantity,
		Price:     cartItem.Price,
		CreatedAt: cartItem.CreatedAt,
		UpdatedAt: cartItem.UpdatedAt,
	}
	return convertedCartItem, nil
}

func (u *CartItemUsecase) UpdateCartItem(ctx context.Context, itemID uuid.UUID, quantity int, price float64) (*model.CartItem, error) {
	cartItem, err := u.CartItemRepository.GetItemByID(u.DB.WithContext(ctx), itemID)
	if err != nil {
		u.Log.WithError(err).Error("Failed to get cart item by ID: ", itemID)
		return nil, utils.WrapMessageAsError(constants.ItemRetrievalFailed)
	}

	if cartItem == nil {
		u.Log.Warn("No cart item found for item ID: ", itemID)
		return nil, utils.WrapMessageAsError(constants.ItemNotFound)
	}

	cartItem.Quantity = quantity
	cartItem.Price = price

	if err := u.CartItemRepository.Update(u.DB.WithContext(ctx), cartItem); err != nil {
		u.Log.WithError(err).Error("Failed to update cart item: ", itemID)
		return nil, utils.WrapMessageAsError(constants.ItemUpdateFailed)
	}

	updatedCartItem := &model.CartItem{
		ID:        cartItem.ID,
		CartID:    cartItem.CartID,
		ProductID: cartItem.ProductID,
		Quantity:  cartItem.Quantity,
		Price:     cartItem.Price,
		CreatedAt: cartItem.CreatedAt,
		UpdatedAt: cartItem.UpdatedAt,
	}

	return updatedCartItem, nil
}

func (u *CartItemUsecase) RemoveItemFromCart(ctx context.Context, itemID uuid.UUID) error {
	cartItem, err := u.CartItemRepository.GetItemByID(u.DB.WithContext(ctx), itemID)
	if err != nil {
		u.Log.WithError(err).Error("Failed to get cart item by ID: ", itemID)
		return utils.WrapMessageAsError(constants.ItemRetrievalFailed)
	}

	if cartItem == nil {
		u.Log.Warn("No cart item found for item ID: ", itemID)
		return utils.WrapMessageAsError(constants.ItemNotFound)
	}

	if err := u.CartItemRepository.DeleteCartItem(u.DB.WithContext(ctx), itemID); err != nil {
		u.Log.WithError(err).Error("Failed to delete cart item: ", itemID)
		return utils.WrapMessageAsError(constants.ItemRemovalFailed)
	}
	return nil
}
