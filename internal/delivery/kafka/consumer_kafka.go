package kafka

import (
	"context"
	"github.com/golectro/order-service/internal/usecase"

	"github.com/segmentio/kafka-go"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type Consumer struct {
	reader  *kafka.Reader
	log     *logrus.Logger
	orderUC *usecase.OrderUsecase
	handler *KafkaHandler
}

func NewConsumer(v *viper.Viper, log *logrus.Logger, orderUC *usecase.OrderUsecase, handler *KafkaHandler) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{v.GetString("KAFKA_BROKERS")},
		Topic:   v.GetString("KAFKA_TOPIC"),
		GroupID: v.GetString("KAFKA_GROUP_ID"),
	})
	return &Consumer{
		reader:  r,
		log:     log,
		orderUC: orderUC,
		handler: handler,
	}
}

func (c *Consumer) Start() {
	go func() {
		defer c.reader.Close()
		c.log.Info("📡 Kafka consumer started, waiting for messages...")

		for {
			m, err := c.reader.ReadMessage(context.Background())
			if err != nil {
				c.log.Errorf("❌ Error reading message: %v", err)
				continue
			}
			c.log.Infof("📥 Received message: %s", string(m.Value))

			c.handler.HandlePaymentEvent(context.Background(), m.Value)
		}
	}()
}
