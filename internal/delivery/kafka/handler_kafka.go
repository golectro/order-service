package kafka

import (
	"context"
	"encoding/json"

	"golectro-order/internal/delivery/grpc/client"
	"golectro-order/internal/delivery/grpc/proto/product"
	"golectro-order/internal/model"
	"golectro-order/internal/usecase"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type PaymentEvent struct {
	InvoiceID string  `json:"id"`
	OrderID   string  `json:"order_id"`
	Status    string  `json:"status"`
	Amount    float64 `json:"amount"`
	PaymentID string  `json:"payment_id"`
}

type KafkaHandler struct {
	log           *logrus.Logger
	orderUseCase  *usecase.OrderUsecase
	productClient *client.ProductClient
}

func NewKafkaHandler(log *logrus.Logger, orderUC *usecase.OrderUsecase, productClient *client.ProductClient) *KafkaHandler {
	return &KafkaHandler{
		log:           log,
		orderUseCase:  orderUC,
		productClient: productClient,
	}
}

func (h *KafkaHandler) HandlePaymentEvent(ctx context.Context, message []byte) {
	var event PaymentEvent
	if err := json.Unmarshal(message, &event); err != nil {
		h.log.Errorf("failed to unmarshal payment event: %v", err)
		return
	}

	h.log.Infof("Handling payment event: %+v", event)

	orderID, err := uuid.Parse(event.OrderID)
	if err != nil {
		h.log.Errorf("invalid order ID: %v", err)
		return
	}
	status := model.OrderStatus(event.Status)
	err = h.orderUseCase.UpdateOrderStatus(ctx, orderID, status, event.InvoiceID)
	if err != nil {
		h.log.Errorf("failed to update order status: %v", err)
		return
	}
	h.log.Infof("Order status updated successfully for order ID: %s", event.OrderID)
	if event.Status == "PAID" {
		h.log.Infof("Order %s payment completed successfully", event.OrderID)
	} else {
		h.log.Warnf("Order %s payment not completed, status: %s", event.OrderID, event.Status)
	}
	h.log.Infof("Payment event handled successfully for order ID: %s", event.OrderID)

	orderItems, err := h.orderUseCase.GetOrderByID(ctx, orderID)
	if err != nil {
		h.log.Errorf("failed to get order by ID: %v", err)
		return
	}
	if orderItems == nil {
		h.log.Warnf("Order not found for ID: %s", orderID)
		return
	}
	h.log.Infof("Order items retrieved successfully for order ID: %s", orderID)

	var decreaseItems []*product.DecreaseQuantityItem
	for _, item := range orderItems.Items {
		decreaseItems = append(decreaseItems, &product.DecreaseQuantityItem{
			ProductId: item.ProductID.String(),
			Quantity:  int32(item.Quantity),
		})
	}

	result := h.productClient.DecreaseQuantityByIds(ctx, decreaseItems)
	h.log.Infof("Product quantities decreased successfully for order ID: %s", orderID)
	if result != nil {
		h.log.Infof("Product quantities updated successfully for order ID: %s", orderID)
	} else {
		h.log.Warnf("No products found to update for order ID: %s", orderID)
	}
	h.log.Infof("Payment event processing completed for order ID: %s", event.OrderID)
}
