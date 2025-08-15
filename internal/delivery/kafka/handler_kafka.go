package kafka

import (
	"context"
	"encoding/json"

	"golectro-order/internal/usecase"

	"github.com/sirupsen/logrus"
)

type PaymentEvent struct {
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
	//
}
