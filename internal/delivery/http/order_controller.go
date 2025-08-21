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

	cart, err := c.CartUseCase.GetCartByID(ctx, auth.ID, request.CartID)
	if err != nil {
		c.Log.Error("Failed to get cart by ID: ", err)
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
	res := utils.SuccessResponse(ctx, http.StatusCreated, constants.SuccessCreateOrder, order)
	ctx.JSON(http.StatusCreated, res)
}
