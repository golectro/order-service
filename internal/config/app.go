package config

import (
	"github.com/golectro/order-service/internal/delivery/grpc/client"
	"github.com/golectro/order-service/internal/delivery/http"
	"github.com/golectro/order-service/internal/delivery/http/middleware"
	"github.com/golectro/order-service/internal/delivery/http/route"
	kafkaConsumer "github.com/golectro/order-service/internal/delivery/kafka"
	"github.com/golectro/order-service/internal/repository"
	"github.com/golectro/order-service/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB          *gorm.DB
	Mongo       *mongo.Database
	App         *gin.Engine
	Redis       *redis.Client
	Log         *logrus.Logger
	Validate    *validator.Validate
	Viper       *viper.Viper
	GRPCClient  *grpc.ClientConn
	KafkaWriter *kafka.Writer
}

func Bootstrap(config *BootstrapConfig) {
	productClient := client.NewProductClient(config.Log, config.Viper)
	addressClient := client.NewUserClient(config.Log, config.Viper)

	orderRepository := repository.NewOrderRepository(config.Log)
	cartRepository := repository.NewCartRepository(config.Log)

	orderUseCase := usecase.NewOrderUsecase(config.DB, config.Log, config.Validate, orderRepository)
	cartUseCase := usecase.NewCartUsecase(config.DB, config.Log, config.Validate, cartRepository)
	cartItemUseCase := usecase.NewCartItemUsecase(config.DB, config.Log, config.Validate, repository.NewCartItemRepository(config.Log))

	orderController := http.NewOrderController(orderUseCase, config.Log, cartUseCase, addressClient)
	cartController := http.NewCartController(cartUseCase, config.Log, productClient, cartItemUseCase)

	authMiddleware := middleware.NewAuth(config.Viper)

	routeConfig := route.RouteConfig{
		App:             config.App,
		AuthMiddleware:  authMiddleware,
		Viper:           config.Viper,
		OrderController: orderController,
		CartController:  cartController,
	}
	routeConfig.Setup()

	handler := kafkaConsumer.NewKafkaHandler(config.Log, orderUseCase, productClient)
	consumer := kafkaConsumer.NewConsumer(config.Viper, config.Log, orderUseCase, handler)
	consumer.Start()
}
