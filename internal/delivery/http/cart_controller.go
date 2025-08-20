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

type CartController struct {
	Log         *logrus.Logger
	CartUseCase *usecase.CartUsecase
}

func NewCartController(cartUseCase *usecase.CartUsecase, log *logrus.Logger) *CartController {
	return &CartController{
		Log:         log,
		CartUseCase: cartUseCase,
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
