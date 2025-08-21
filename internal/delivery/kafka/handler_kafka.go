package kafka

import (
	"context"
	"encoding/json"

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
	log          *logrus.Logger
	orderUseCase *usecase.OrderUsecase
}

func NewKafkaHandler(log *logrus.Logger, orderUC *usecase.OrderUsecase) *KafkaHandler {
	return &KafkaHandler{
		log:          log,
		orderUseCase: orderUC,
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
}
