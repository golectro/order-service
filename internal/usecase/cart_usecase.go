package usecase

import (
	"context"
	"golectro-order/internal/constants"
	"golectro-order/internal/model"
	"golectro-order/internal/repository"
	"golectro-order/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type CartUsecase struct {
	DB             *gorm.DB
	Log            *logrus.Logger
	Validate       *validator.Validate
	CartRepository *repository.CartRepository
}

func NewCartUsecase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, orderRepository *repository.CartRepository) *CartUsecase {
	return &CartUsecase{
		DB:             db,
		Log:            log,
		Validate:       validate,
		CartRepository: orderRepository,
	}
}

func (u *CartUsecase) GetCart(ctx context.Context, userID uuid.UUID) (*model.Cart, error) {
	cart, err := u.CartRepository.GetByUserID(u.DB.WithContext(ctx), userID)
	if err != nil {
		u.Log.WithError(err).Error("Failed to get cart by user ID: ", userID)
		return nil, utils.WrapMessageAsError(constants.CartNotFound)
	}

	if cart == nil {
		u.Log.Warn("No cart found for user ID: ", userID)
		return nil, utils.WrapMessageAsError(constants.CartNotFound)
	}

	var cartItems []model.CartItem
	for _, item := range cart.CartItems {
		cartItems = append(cartItems, model.CartItem{
			ID:        item.ID,
			CartID:    item.CartID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Price,
		})
	}

	cartResponse := &model.Cart{
		ID:        cart.ID,
		UserID:    cart.UserID,
		CartItems: cartItems,
		CreatedAt: cart.CreatedAt,
		UpdatedAt: cart.UpdatedAt,
	}
	return cartResponse, nil
}

func (u *CartUsecase) CreateCart(ctx context.Context, userID uuid.UUID) (*model.Cart, error) {
	cart := &model.Cart{
		UserID: userID,
	}

	if err := u.Validate.Struct(cart); err != nil {
		u.Log.WithError(err).Error("Validation failed for cart creation")
		return nil, utils.WrapMessageAsError(constants.CartCreationFailed)
	}

	newCart := &model.Cart{
		ID:     uuid.New(),
		UserID: userID,
		Status: model.CartStatusActive,
	}

	if err := u.DB.WithContext(ctx).Create(newCart).Error; err != nil {
		u.Log.WithError(err).Error("Failed to create cart")
		return nil, utils.WrapMessageAsError(constants.CartCreationFailed)
	}

	return newCart, nil
}
