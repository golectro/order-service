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
			CreatedAt: item.CreatedAt,
			UpdatedAt: item.UpdatedAt,
		})
	}

	cartResponse := &model.Cart{
		ID:        cart.ID,
		UserID:    cart.UserID,
		Status:    model.CartStatus(cart.Status),
		CartItems: cartItems,
		CreatedAt: cart.CreatedAt,
		UpdatedAt: cart.UpdatedAt,
	}
	return cartResponse, nil
}

func (u *CartUsecase) GetCartByID(ctx context.Context, userID, cartID uuid.UUID) (*model.Cart, error) {
	cart, err := u.CartRepository.GetByUserIDAndCartID(u.DB.WithContext(ctx), userID, cartID)
	if err != nil {
		u.Log.WithError(err).Error("Failed to get cart by user ID and cart ID: ", userID, cartID)
		return nil, utils.WrapMessageAsError(constants.CartNotFound)
	}

	if cart == nil {
		u.Log.Warn("No cart found for user ID: ", userID, " and cart ID: ", cartID)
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

func (u *CartUsecase) GetCartActiveByID(ctx context.Context, userID uuid.UUID, cartID string) (*model.Cart, error) {
	cartUUID, err := uuid.Parse(cartID)
	if err != nil {
		u.Log.WithError(err).Error("Invalid cart ID format: ", cartID)
		return nil, utils.WrapMessageAsError(constants.CartNotFound)
	}

	cart, err := u.CartRepository.GetByUserID(u.DB.WithContext(ctx), userID)
	if err != nil {
		u.Log.WithError(err).Error("Failed to get cart by user ID: ", userID)
		return nil, utils.WrapMessageAsError(constants.CartActiveNotFound)
	}

	if cart == nil || cart.ID != cartUUID {
		u.Log.Warn("No active cart found for user ID: ", userID)
		return nil, utils.WrapMessageAsError(constants.CartActiveNotFound)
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

func (u *CartUsecase) AddItemToCart(ctx context.Context, userID uuid.UUID, cartID string, productID uuid.UUID, quantity int, price float64) ([]model.CartItem, error) {
	cartUUID, err := uuid.Parse(cartID)
	if err != nil {
		u.Log.WithError(err).Error("Invalid cart ID format: ", cartID)
		return nil, utils.WrapMessageAsError(constants.CartNotFound)
	}

	request := &model.AddItemToCartRequest{
		ProductID: productID,
		Quantity:  quantity,
	}

	if err := u.Validate.Struct(request); err != nil {
		message := utils.TranslateValidationError(u.Validate, err)
		return nil, utils.WrapMessageAsError(message)
	}

	cart, err := u.CartRepository.GetItemsByCartID(u.DB.WithContext(ctx), cartUUID)
	if err != nil || cart == nil {
		u.Log.WithError(err).Error("Cart not found for ID: ", cartID)
		return nil, utils.WrapMessageAsError(constants.CartNotFound)
	}

	newItem := &model.CartItem{
		ID:        uuid.New(),
		CartID:    cartUUID,
		ProductID: productID,
		Quantity:  quantity,
		Price:     price,
	}

	if err := u.DB.WithContext(ctx).Create(newItem).Error; err != nil {
		u.Log.WithError(err).Error("Failed to add item to cart")
		return nil, utils.WrapMessageAsError(constants.ItemAdditionFailed)
	}

	cartItemsEntity, err := u.CartRepository.GetItemsByCartID(u.DB.WithContext(ctx), cartUUID)
	if err != nil {
		u.Log.WithError(err).Error("Failed to retrieve updated cart items")
		return nil, utils.WrapMessageAsError(constants.ItemAdditionFailed)
	}

	var cartItems []model.CartItem
	for _, item := range cartItemsEntity {
		cartItems = append(cartItems, model.CartItem{
			ID:        item.ID,
			CartID:    item.CartID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Price,
		})
	}

	return cartItems, nil
}

func (u *CartUsecase) ClearCart(ctx context.Context, userID uuid.UUID) error {
	cart, err := u.CartRepository.GetByUserID(u.DB.WithContext(ctx), userID)
	if err != nil {
		u.Log.WithError(err).Error("Failed to get cart by user ID: ", userID)
		return utils.WrapMessageAsError(constants.CartNotFound)
	}

	if cart == nil {
		u.Log.Warn("No cart found for user ID: ", userID)
		return utils.WrapMessageAsError(constants.CartNotFound)
	}

	if err := u.CartRepository.ClearCart(u.DB.WithContext(ctx), cart.ID); err != nil {
		u.Log.WithError(err).Error("Failed to clear cart for user ID: ", userID)
		return utils.WrapMessageAsError(constants.CartClearFailed)
	}

	return nil
}
