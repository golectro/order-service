package http

import (
	"github.com/golectro/order-service/internal/constants"
	"github.com/golectro/order-service/internal/delivery/grpc/client"
	"github.com/golectro/order-service/internal/delivery/http/middleware"
	"github.com/golectro/order-service/internal/model"
	"github.com/golectro/order-service/internal/usecase"
	"github.com/golectro/order-service/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type CartController struct {
	Log             *logrus.Logger
	CartUseCase     *usecase.CartUsecase
	CartItemUseCase *usecase.CartItemUsecase
	ProductClient   *client.ProductClient
}

func NewCartController(cartUseCase *usecase.CartUsecase, log *logrus.Logger, productClient *client.ProductClient, cartItemUseCase *usecase.CartItemUsecase) *CartController {
	return &CartController{
		Log:             log,
		CartUseCase:     cartUseCase,
		ProductClient:   productClient,
		CartItemUseCase: cartItemUseCase,
	}
}

func (c *CartController) GetCart(ctx *gin.Context) {
	auth := middleware.GetUser(ctx)

	result, err := c.CartUseCase.GetCart(ctx, auth.ID)
	if err != nil {
		c.Log.Error("Failed to get cart: ", err)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.CartNotFound, err)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.CartFound, result)
	ctx.JSON(http.StatusOK, res)
}

func (c *CartController) CreateCart(ctx *gin.Context) {
	auth := middleware.GetUser(ctx)

	cart, err := c.CartUseCase.CreateCart(ctx, auth.ID)
	if err != nil {
		c.Log.Error("Failed to create cart: ", err)
		res := utils.FailedResponse(ctx, http.StatusInternalServerError, constants.CartCreationFailed, err)
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, res)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusCreated, constants.CartCreated, cart)
	ctx.JSON(http.StatusCreated, res)
}

func (c *CartController) AddItemToCart(ctx *gin.Context) {
	auth := middleware.GetUser(ctx)
	request := new(model.AddItemToCartRequest)

	cart, err := c.CartUseCase.GetCart(ctx, auth.ID)
	if err != nil {
		c.Log.Error("Failed to get cart: ", err)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.CartNotFound, err)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}

	if cart == nil {
		c.Log.Warn("No cart found for user ID: ", auth.ID)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.CartNotFound, nil)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}

	cartID, err := utils.ParseUUID(cart.ID.String())
	if err != nil {
		c.Log.Error("Failed to parse cart ID: ", err)
		res := utils.FailedResponse(ctx, http.StatusBadRequest, constants.InvalidRequestBody, err)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}

	if err := ctx.ShouldBind(request); err != nil {
		c.Log.Error("Invalid request body: ", err)
		res := utils.FailedResponse(ctx, http.StatusBadRequest, constants.InvalidRequestBody, err)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}

	product, err := c.ProductClient.GetProductByID(ctx, request.ProductID.String())
	if err != nil {
		c.Log.Error("Failed to get product by ID: ", err)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.ProductNotFound, nil)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}

	if product == nil {
		c.Log.Warn("Product not found for ID: ", request.ProductID)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.ProductNotFound, nil)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}

	if product.Quantity < int32(request.Quantity) {
		c.Log.Warn("Insufficient product quantity for ID: ", request.ProductID)
		res := utils.FailedResponse(ctx, http.StatusBadRequest, constants.InsufficientProductQuantity, nil)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}

	items, err := c.CartUseCase.AddItemToCart(ctx, auth.ID, cartID.String(), request.ProductID, request.Quantity, product.Price)
	if err != nil {
		c.Log.Error("Failed to add item to cart: ", err)
		res := utils.FailedResponse(ctx, http.StatusInternalServerError, constants.ItemAdditionFailed, err)
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, res)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.ItemAddedToCart, items)
	ctx.JSON(http.StatusOK, res)
}

func (c *CartController) UpdateCartItem(ctx *gin.Context) {
	auth := middleware.GetUser(ctx)
	request := new(model.UpdateCartItemRequest)

	cart, err := c.CartUseCase.GetCart(ctx, auth.ID)
	if err != nil {
		c.Log.Error("Failed to get cart: ", err)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.CartNotFound, err)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}

	if cart == nil {
		c.Log.Warn("No cart found for user ID: ", auth.ID)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.CartNotFound, nil)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}

	cartID, err := utils.ParseUUID(cart.ID.String())
	if err != nil {
		c.Log.Error("Failed to parse cart ID: ", err)
		res := utils.FailedResponse(ctx, http.StatusBadRequest, constants.InvalidRequestBody, err)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}

	itemIDParam := ctx.Param("item_id")
	itemID, err := utils.ParseUUID(itemIDParam)
	if err != nil {
		c.Log.Error("Failed to parse item ID: ", err)
		res := utils.FailedResponse(ctx, http.StatusBadRequest, constants.InvalidRequestBody, err)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}

	if err := ctx.ShouldBind(request); err != nil {
		c.Log.Error("Invalid request body: ", err)
		res := utils.FailedResponse(ctx, http.StatusBadRequest, constants.InvalidRequestBody, err)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}

	item, err := c.CartItemUseCase.GetCartItemByID(ctx, itemID)
	if err != nil {
		c.Log.Error("Failed to get cart item by ID: ", err)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.ItemNotFound, err)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}
	if item == nil || item.CartID.String() != cartID.String() {
		c.Log.Warn("Cart item not found for ID: ", itemID)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.ItemNotFound, nil)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}
	product, err := c.ProductClient.GetProductByID(ctx, item.ProductID.String())
	if err != nil {
		c.Log.Error("Failed to get product by ID: ", err)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.ProductNotFound, nil)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}
	if product == nil {
		c.Log.Warn("Product not found for ID: ", item.ProductID)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.ProductNotFound, nil)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}
	if product.Quantity < int32(request.Quantity) {
		c.Log.Warn("Insufficient product quantity for ID: ", item.ProductID)
		res := utils.FailedResponse(ctx, http.StatusBadRequest, constants.InsufficientProductQuantity, nil)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}
	updatedItem, err := c.CartItemUseCase.UpdateCartItem(ctx, itemID, request.Quantity, product.Price)
	if err != nil {
		c.Log.Error("Failed to update cart item: ", err)
		res := utils.FailedResponse(ctx, http.StatusInternalServerError, constants.ItemUpdateFailed, err)
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, res)
		return
	}
	res := utils.SuccessResponse(ctx, http.StatusOK, constants.ItemUpdated, updatedItem)
	ctx.JSON(http.StatusOK, res)
}

func (c *CartController) RemoveItemFromCart(ctx *gin.Context) {
	auth := middleware.GetUser(ctx)

	cart, err := c.CartUseCase.GetCart(ctx, auth.ID)
	if err != nil {
		c.Log.Error("Failed to get cart: ", err)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.CartNotFound, err)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}

	if cart == nil {
		c.Log.Warn("No cart found for user ID: ", auth.ID)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.CartNotFound, nil)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}

	cartID, err := utils.ParseUUID(cart.ID.String())
	if err != nil {
		c.Log.Error("Failed to parse cart ID: ", err)
		res := utils.FailedResponse(ctx, http.StatusBadRequest, constants.InvalidRequestBody, err)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}

	itemIDParam := ctx.Param("item_id")
	itemID, err := utils.ParseUUID(itemIDParam)
	if err != nil {
		c.Log.Error("Failed to parse item ID: ", err)
		res := utils.FailedResponse(ctx, http.StatusBadRequest, constants.InvalidRequestBody, err)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}

	item, err := c.CartItemUseCase.GetCartItemByID(ctx, itemID)
	if err != nil {
		c.Log.Error("Failed to get cart item by ID: ", err)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.ItemNotFound, err)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}
	if item == nil || item.CartID.String() != cartID.String() {
		c.Log.Warn("Cart item not found for ID: ", itemID)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.ItemNotFound, nil)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}

	if err := c.CartItemUseCase.RemoveItemFromCart(ctx, itemID); err != nil {
		c.Log.Error("Failed to remove item from cart: ", err)
		res := utils.FailedResponse(ctx, http.StatusInternalServerError, constants.ItemRemovalFailed, err)
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, res)
		return
	}
	res := utils.SuccessResponse(ctx, http.StatusOK, constants.ItemRemovedFromCart, true)
	ctx.JSON(http.StatusOK, res)
}
