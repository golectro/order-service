package config

import (
	"github.com/golectro/order-service/internal/delivery/grpc"
	"github.com/golectro/order-service/internal/repository"
	"github.com/golectro/order-service/internal/usecase"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

func StartGRPC(viper *viper.Viper, db *gorm.DB, validate *validator.Validate, log *logrus.Logger) {
	orderRepository := repository.NewOrderRepository(log)

	orderUseCase := usecase.NewOrderUsecase(db, log, validate, orderRepository)

	port := viper.GetInt("GRPC_PORT")
	grpc.StartGRPCServer(orderUseCase, port, viper)
}
