package usecase

import (
	"context"
	"encoding/json"
	"golectro-order/internal/constants"
	"golectro-order/internal/entity"
	"golectro-order/internal/model"
	"golectro-order/internal/repository"
	"golectro-order/internal/utils"
	"time"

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
			CreatedAt:   order.CreatedAt,
			UpdatedAt:   order.UpdatedAt,
			Items:       items,
		}
	}

	return orderResponses, nil
}

func (u *OrderUsecase) GetOrderByID(ctx context.Context, orderID uuid.UUID) (*model.Order, error) {
	order, err := u.OrderRepository.GetByID(u.DB.WithContext(ctx), orderID)
	if err != nil {
		u.Log.Error("Failed to get order by ID: ", err)
		return nil, utils.WrapMessageAsError(constants.FailedGetOrder)
	}

	if order == nil {
		u.Log.Warn("Order not found for ID: ", orderID)
		return nil, utils.WrapMessageAsError(constants.OrderNotFound)
	}

	items := make([]model.OrderItem, len(order.OrderItems))
	for i, item := range order.OrderItems {
		items[i] = model.OrderItem{
			ID:        item.ID,
			ProductID: item.ProductID,
			Quantity:  int(item.Quantity),
			Price:     item.Price,
		}
	}

	return &model.Order{
		ID:          order.ID,
		UserID:      order.UserID,
		TotalAmount: order.TotalAmount,
		InvoiceID:   order.InvoiceID,
		Status:      model.OrderStatus(order.Status),
		CreatedAt:   order.CreatedAt,
		UpdatedAt:   order.UpdatedAt,
		Items:       items,
	}, nil
}

func (u *OrderUsecase) CreateOrder(ctx context.Context, userID uuid.UUID, cart *model.Cart, address *model.Address) (*model.Order, error) {

	totalAmount := 0.0
	for _, item := range cart.CartItems {
		totalAmount += item.Price * float64(item.Quantity)
	}

	entityOrder := &entity.Order{
		ID:          uuid.New(),
		UserID:      userID,
		TotalAmount: totalAmount,
		InvoiceID:   nil,
		Status:      entity.OrderStatus(model.OrderStatusPending),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	entityOrder.OrderItems = make([]entity.OrderItem, len(cart.CartItems))
	for i, item := range cart.CartItems {
		entityOrder.OrderItems[i] = entity.OrderItem{
			ID:        uuid.New(),
			ProductID: item.ProductID,
			Quantity:  int64(item.Quantity),
			Price:     item.Price,
		}
	}

	addressBytes, err := json.Marshal(&model.Address{
		Label:       address.Label,
		Recipient:   address.Recipient,
		Phone:       address.Phone,
		AddressLine: address.AddressLine,
		City:        address.City,
		Province:    address.Province,
		PostalCode:  address.PostalCode,
		IsDefault:   address.IsDefault,
		Encrypted:   address.Encrypted,
	})
	if err != nil {
		u.Log.Error("Failed to marshal address: ", err)
		return nil, utils.WrapMessageAsError(constants.FailedCreateOrder)
	}

	entityShipment := &entity.Shipment{
		ID:        uuid.New(),
		OrderID:   entityOrder.ID,
		Address:   addressBytes,
		Status:    string(model.ShipmentStatusPending),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	resp, err := u.OrderRepository.CreateOrderWithShipment(u.DB.WithContext(ctx), entityOrder, entityShipment)
	if err != nil {
		u.Log.Error("Failed to create order with shipment: ", err)
		return nil, utils.WrapMessageAsError(constants.FailedCreateOrder)
	}
	u.Log.Info("Order created successfully with ID: ", resp.ID)
	items := make([]model.OrderItem, len(resp.OrderItems))
	for i, item := range resp.OrderItems {
		items[i] = model.OrderItem{
			ID:        item.ID,
			ProductID: item.ProductID,
			Quantity:  int(item.Quantity),
			Price:     item.Price,
		}
	}

	var invoiceID *uuid.UUID
	if resp.InvoiceID != nil {
		invoiceID = resp.InvoiceID
	} else {
		invoiceID = nil
	}

	return &model.Order{
		ID:          resp.ID,
		UserID:      resp.UserID,
		TotalAmount: resp.TotalAmount,
		InvoiceID:   invoiceID,
		Status:      model.OrderStatus(resp.Status),
		CreatedAt:   resp.CreatedAt,
		UpdatedAt:   resp.UpdatedAt,
		Items:       items,
		Shipments: []model.Shipment{
			{
				ID:        resp.Shipment.ID,
				OrderID:   resp.Shipment.OrderID,
				Address:   string(resp.Shipment.Address),
				Status:    model.ShipmentStatus(resp.Shipment.Status),
				CreatedAt: resp.Shipment.CreatedAt,
				UpdatedAt: resp.Shipment.UpdatedAt,
			},
		},
	}, nil
}

func (u *OrderUsecase) UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, status model.OrderStatus, invoiceID string) error {
	order, err := u.OrderRepository.GetByID(u.DB.WithContext(ctx), orderID)
	if err != nil {
		u.Log.Error("Failed to get order by ID: ", err)
		return utils.WrapMessageAsError(constants.FailedGetOrder)
	}

	if order == nil {
		u.Log.Warn("Order not found for ID: ", orderID)
		return utils.WrapMessageAsError(constants.OrderNotFound)
	}

	order.Status = entity.OrderStatus(status)
	if invoiceID != "" {
		invoiceUUID, err := uuid.Parse(invoiceID)
		if err != nil {
			u.Log.Error("Invalid invoice ID: ", err)
			return utils.WrapMessageAsError(constants.InvalidInvoiceID)
		}
		order.InvoiceID = &invoiceUUID
	} else {
		order.InvoiceID = nil
	}
	order.UpdatedAt = time.Now()

	if err := u.OrderRepository.Update(u.DB.WithContext(ctx), order); err != nil {
		u.Log.Error("Failed to update order status: ", err)
		return utils.WrapMessageAsError(constants.FailedUpdateOrderStatus)
	}

	u.Log.Info("Order status updated successfully for ID: ", orderID)
	return nil
}
