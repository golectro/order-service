package usecase

import (
	"context"
	"golectro-order/internal/constants"
	"golectro-order/internal/model"
	"golectro-order/internal/repository"
	"golectro-order/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type OrderUsecase struct {
	DB              *gorm.DB
	Log             *logrus.Logger
	Validate        *validator.Validate
	OrderRepository *repository.OrderRepository
}

func NewOrderUsecase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, orderRepository *repository.OrderRepository) *OrderUsecase {
	return &OrderUsecase{
		DB:              db,
		Log:             log,
		Validate:        validate,
		OrderRepository: orderRepository,
	}
}

func (u *OrderUsecase) GetOrders(ctx context.Context, userID uuid.UUID) ([]model.Order, error) {
	orders, err := u.OrderRepository.GetByUserID(u.DB.WithContext(ctx), userID)
	if err != nil {
		u.Log.Error("Failed to get orders: ", err)
		return nil, err
	}

	if len(orders) == 0 {
		u.Log.Warn("No orders found for user ID: ", userID)
		return nil, utils.WrapMessageAsError(constants.OrderNotFound)
	}

	orderResponses := make([]model.Order, len(orders))
	for i, order := range orders {
		items := make([]model.OrderItem, len(order.OrderItems))
		for j, item := range order.OrderItems {
			items[j] = model.OrderItem{
				ID:        item.ID,
				ProductID: item.ProductID,
				Quantity:  int(item.Quantity),
				Price:     item.Price,
			}
		}

		orderResponses[i] = model.Order{
			ID:          order.ID,
			UserID:      order.UserID,
			TotalAmount: order.TotalAmount,
			InvoiceID:   order.InvoiceID,
			Status:      model.OrderStatus(order.Status),
			CreatedAt:   order.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   order.UpdatedAt.Format("2006-01-02 15:04:05"),
			Items:       items,
		}
	}

	return orderResponses, nil
}
