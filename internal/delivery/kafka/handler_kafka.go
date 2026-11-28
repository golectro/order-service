package kafka

import (
	"context"
	"encoding/json"

	"github.com/golectro/order-service/internal/delivery/grpc/client"
	"github.com/golectro/order-service/internal/delivery/grpc/proto/product"
	"github.com/golectro/order-service/internal/model"
	"github.com/golectro/order-service/internal/usecase"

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
	becamePaid, err := h.orderUseCase.UpdateOrderStatus(ctx, orderID, status, event.InvoiceID)
	if err != nil {
		h.log.Errorf("failed to update order status: %v", err)
		return
	}
	if !becamePaid {
		// Not a payment (e.g. EXPIRED), or a repeat of one already handled: stock must not change.
		h.log.Infof("Order %s status event %s handled; stock unchanged", event.OrderID, event.Status)
		return
	}
	h.log.Infof("Order %s paid; reducing stock", event.OrderID)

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

	if err := h.productClient.DecreaseQuantityByIds(ctx, decreaseItems); err != nil {
		h.log.Errorf("failed to decrease product quantities for order ID %s: %v", orderID, err)
		return
	}
	h.log.Infof("Product quantities decreased for order ID: %s", orderID)
	h.log.Infof("Payment event processing completed for order ID: %s", event.OrderID)
}
