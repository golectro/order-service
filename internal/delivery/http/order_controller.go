package http

import (
	"golectro-order/internal/constants"
	"golectro-order/internal/delivery/http/middleware"
	"golectro-order/internal/usecase"
	"golectro-order/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type OrderController struct {
	Log          *logrus.Logger
	OrderUseCase *usecase.OrderUsecase
}

func NewOrderController(orderUseCase *usecase.OrderUsecase, log *logrus.Logger) *OrderController {
	return &OrderController{
		Log:          log,
		OrderUseCase: orderUseCase,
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
