package http

import (
	"golectro-order/internal/constants"
	"golectro-order/internal/delivery/grpc/client"
	"golectro-order/internal/delivery/http/middleware"
	"golectro-order/internal/model"
	"golectro-order/internal/usecase"
	"golectro-order/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type CartController struct {
	Log           *logrus.Logger
	CartUseCase   *usecase.CartUsecase
	ProductClient *client.ProductClient
}

func NewCartController(cartUseCase *usecase.CartUsecase, log *logrus.Logger, productClient *client.ProductClient) *CartController {
	return &CartController{
		Log:           log,
		CartUseCase:   cartUseCase,
		ProductClient: productClient,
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
