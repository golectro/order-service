package config

import (
	"golectro-order/internal/delivery/http"
	"golectro-order/internal/delivery/http/middleware"
	"golectro-order/internal/delivery/http/route"
	"golectro-order/internal/repository"
	"golectro-order/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/hashicorp/vault/api"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB         *gorm.DB
	Mongo      *mongo.Database
	App        *gin.Engine
	Redis      *redis.Client
	Log        *logrus.Logger
	Validate   *validator.Validate
	Viper      *viper.Viper
	GRPCClient *grpc.ClientConn
	Vault      *api.Client
}

func Bootstrap(config *BootstrapConfig) {
	orderRepository := repository.NewOrderRepository(config.Log)

	orderUseCase := usecase.NewOrderUsecase(config.DB, config.Log, config.Validate, orderRepository)

	orderController := http.NewOrderController(orderUseCase, config.Log)

	authMiddleware := middleware.NewAuth(config.Viper)

	routeConfig := route.RouteConfig{
		App:             config.App,
		AuthMiddleware:  authMiddleware,
		Viper:           config.Viper,
		OrderController: orderController,
	}
	routeConfig.Setup()
}
