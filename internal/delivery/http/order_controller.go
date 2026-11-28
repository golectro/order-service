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
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type OrderController struct {
	Log           *logrus.Logger
	OrderUseCase  *usecase.OrderUsecase
	CartUseCase   *usecase.CartUsecase
	AddressClient *client.UserClient
}

func NewOrderController(orderUseCase *usecase.OrderUsecase, log *logrus.Logger, cartUseCase *usecase.CartUsecase, addressClient *client.UserClient) *OrderController {
	return &OrderController{
		Log:           log,
		OrderUseCase:  orderUseCase,
		CartUseCase:   cartUseCase,
		AddressClient: addressClient,
	}
}

func (c *OrderController) GetOrders(ctx *gin.Context) {
	auth := middleware.GetUser(ctx)

	result, err := c.OrderUseCase.GetOrders(ctx, auth.ID)
	if err != nil {
		c.Log.Error("Failed to get orders: ", err)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.OrderNotFound, err)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.OrderFound, result)
	ctx.JSON(http.StatusOK, res)
}

func (c *OrderController) CreateOrder(ctx *gin.Context) {
	auth := middleware.GetUser(ctx)

	request := new(model.OrderRequest)
	if err := ctx.ShouldBindJSON(request); err != nil {
		c.Log.Error("Failed to bind order request: ", err)
		res := utils.FailedResponse(ctx, http.StatusBadRequest, constants.InvalidOrderRequest, err)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}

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
	if len(cart.CartItems) == 0 || cart.CartItems == nil || cart.CartItems[0].ID == (uuid.UUID{}) {
		c.Log.Warn("Cart is empty for user ID: ", auth.ID)
		res := utils.FailedResponse(ctx, http.StatusBadRequest, constants.CartEmpty, nil)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}

	authHeader := ctx.GetHeader("Authorization")
	addresses, err := c.AddressClient.GetAddress(authHeader)
	if err != nil {
		c.Log.Error("Failed to get addresses: ", err)
		res := utils.FailedResponse(ctx, http.StatusInternalServerError, constants.AddressRetrievalFailed, err)
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, res)
		return
	}
	if addresses == nil || len(addresses.Addresses) == 0 {
		c.Log.Warn("No addresses found for user ID: ", auth.ID)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.AddressRetrievalFailed, nil)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}

	var selectedAddress *model.Address
	for _, addr := range addresses.Addresses {
		if addr.Id == request.AddressID.String() {
			selectedAddress = &model.Address{
				ID:          addr.Id,
				Label:       addr.Label,
				Recipient:   addr.Recipient,
				Phone:       addr.Phone,
				AddressLine: addr.AddressLine,
				City:        addr.City,
				Province:    addr.Province,
				PostalCode:  addr.PostalCode,
				IsDefault:   addr.IsDefault,
				Encrypted:   addr.Encrypted,
			}
			break
		}
	}

	if selectedAddress == nil {
		c.Log.Warn("Address not found for address_id: ", request.AddressID)
		res := utils.FailedResponse(ctx, http.StatusNotFound, constants.AddressNotFound, nil)
		ctx.AbortWithStatusJSON(http.StatusNotFound, res)
		return
	}

	order, err := c.OrderUseCase.CreateOrder(ctx, auth.ID, cart, selectedAddress)
	if err != nil {
		c.Log.Error("Failed to create order: ", err)
		res := utils.FailedResponse(ctx, http.StatusInternalServerError, constants.FailedCreateOrder, err)
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, res)
		return
	}

	err = c.CartUseCase.ClearCart(ctx, auth.ID)
	if err != nil {
		c.Log.Error("Failed to clear cart after order creation: ", err)
		res := utils.FailedResponse(ctx, http.StatusInternalServerError, constants.CartClearFailed, err)
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, res)
		return
	}

	_, err = c.CartUseCase.CreateCart(ctx, auth.ID)
	if err != nil {
		c.Log.Error("Failed to create cart: ", err)
		res := utils.FailedResponse(ctx, http.StatusInternalServerError, constants.CartCreationFailed, err)
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, res)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusCreated, constants.SuccessCreateOrder, order)
	ctx.JSON(http.StatusCreated, res)
}
