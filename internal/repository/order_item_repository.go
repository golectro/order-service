package repository

import (
	"github.com/golectro/order-service/internal/entity"

	"github.com/sirupsen/logrus"
)

type OrderItemRepository struct {
	Repository[entity.OrderItem]
	Log *logrus.Logger
}

func NewOrderItemRepository(log *logrus.Logger) *OrderRepository {
	return &OrderRepository{
		Log: log,
	}
}
