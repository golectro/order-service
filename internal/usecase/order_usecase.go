package usecase

import (
	"context"
	"encoding/json"
	"github.com/golectro/order-service/internal/constants"
	"github.com/golectro/order-service/internal/entity"
	"github.com/golectro/order-service/internal/model"
	"github.com/golectro/order-service/internal/repository"
	"github.com/golectro/order-service/internal/utils"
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

// UpdateOrderStatus applies a payment event to an order. It reports becamePaid = true only for the event that moves
// the order into a paid status for the first time, so the caller reduces stock exactly once: repeated deliveries,
// a SETTLED after PAID, or a late EXPIRED leave a paid order untouched.
func (u *OrderUsecase) UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, status model.OrderStatus, invoiceID string) (becamePaid bool, err error) {
	order, err := u.OrderRepository.GetByID(u.DB.WithContext(ctx), orderID)
	if err != nil {
		u.Log.Error("Failed to get order by ID: ", err)
		return false, utils.WrapMessageAsError(constants.FailedGetOrder)
	}

	if order == nil {
		u.Log.Warn("Order not found for ID: ", orderID)
		return false, utils.WrapMessageAsError(constants.OrderNotFound)
	}

	var invoiceUUID *uuid.UUID
	if invoiceID != "" {
		parsed, err := uuid.Parse(invoiceID)
		if err != nil {
			u.Log.Error("Invalid invoice ID: ", err)
			return false, utils.WrapMessageAsError(constants.InvalidInvoiceID)
		}
		invoiceUUID = &parsed
	}

	updated, err := u.OrderRepository.UpdateStatusUnlessPaid(u.DB.WithContext(ctx), orderID, entity.OrderStatus(status), invoiceUUID)
	if err != nil {
		return false, utils.WrapMessageAsError(constants.FailedUpdateOrderStatus)
	}
	if !updated {
		u.Log.Infof("Order %s is already paid; ignoring status %s", orderID, status)
		return false, nil
	}

	u.Log.Info("Order status updated successfully for ID: ", orderID)
	return IsPaidStatus(status), nil
}

// IsPaidStatus reports whether a payment status means the order has been paid.
func IsPaidStatus(status model.OrderStatus) bool {
	for _, paid := range repository.PaidStatuses {
		if string(paid) == string(status) {
			return true
		}
	}
	return false
}
