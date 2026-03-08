package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"order-processing-system/internal/config"
	"order-processing-system/internal/models"

	"github.com/segmentio/kafka-go"
)

type Producer interface {
	PublishOrderEvent(ctx context.Context, event models.OrderEvent) error
	Close() error
}

type producer struct {
	writer *kafka.Writer
	topic  string
}

func NewProducer(cfg *config.KafkaConfig) (Producer, error) {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Topic:        cfg.Topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		MaxAttempts:  3,
	}

	return &producer{
		writer: writer,
		topic:  cfg.Topic,
	}, nil
}

func (p *producer) PublishOrderEvent(ctx context.Context, event models.OrderEvent) error {
	message, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal order event: %w", err)
	}

	err = p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(event.OrderID),
		Value: message,
		Time:  event.Timestamp,
	})
	if err != nil {
		return fmt.Errorf("failed to write message to kafka: %w", err)
	}

	return nil
}

func (p *producer) Close() error {
	return p.writer.Close()
}

type Consumer interface {
	Start(ctx context.Context, handler func(models.OrderEvent) error) error
	Close() error
}

type consumer struct {
	reader *kafka.Reader
}

func NewConsumer(cfg *config.KafkaConfig) (Consumer, error) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		Topic:    cfg.Topic,
		GroupID:  cfg.GroupID,
		MinBytes: cfg.MinBytes,
		MaxBytes: cfg.MaxBytes,
		MaxWait:  cfg.MaxWait,
	})

	return &consumer{
		reader: reader,
	}, nil
}

func (c *consumer) Start(ctx context.Context, handler func(models.OrderEvent) error) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			message, err := c.reader.ReadMessage(ctx)
			if err != nil {
				return fmt.Errorf("failed to read message: %w", err)
			}

			var event models.OrderEvent
			if err := json.Unmarshal(message.Value, &event); err != nil {
				return fmt.Errorf("failed to unmarshal message: %w", err)
			}

			if err := handler(event); err != nil {
				return fmt.Errorf("failed to handle message: %w", err)
			}
		}
	}
}

func (c *consumer) Close() error {
	return c.reader.Close()
}
