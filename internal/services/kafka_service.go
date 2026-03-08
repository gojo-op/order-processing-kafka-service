package services

import (
	"context"
	"fmt"
	"order-processing-system/internal/kafka"
	"order-processing-system/internal/models"
	"order-processing-system/internal/repositories"
)

type OrderEventHandler interface {
	HandleOrderEvent(ctx context.Context, event models.OrderEvent) error
}

type orderEventHandler struct {
	orderRepo repositories.OrderRepository
}

func NewOrderEventHandler(orderRepo repositories.OrderRepository) OrderEventHandler {
	return &orderEventHandler{
		orderRepo: orderRepo,
	}
}

func (h *orderEventHandler) HandleOrderEvent(ctx context.Context, event models.OrderEvent) error {
	switch event.Type {
	case "ORDER_CREATED":
		return h.handleOrderCreated(ctx, event)
	case "ORDER_STATUS_UPDATED":
		return h.handleOrderStatusUpdated(ctx, event)
	case "ORDER_CANCELLED":
		return h.handleOrderCancelled(ctx, event)
	default:
		return fmt.Errorf("unknown event type: %s", event.Type)
	}
}

func (h *orderEventHandler) handleOrderCreated(ctx context.Context, event models.OrderEvent) error {
	fmt.Printf("Order created: %s for customer %s with status %s\n", event.OrderID, event.CustomerID, event.Status)
	
	// Add business logic for order creation
	// For example: send confirmation email, update inventory, etc.
	
	return nil
}

func (h *orderEventHandler) handleOrderStatusUpdated(ctx context.Context, event models.OrderEvent) error {
	fmt.Printf("Order status updated: %s to %s\n", event.OrderID, event.Status)
	
	// Add business logic for status updates
	// For example: send status update notifications, trigger workflows, etc.
	
	return nil
}

func (h *orderEventHandler) handleOrderCancelled(ctx context.Context, event models.OrderEvent) error {
	fmt.Printf("Order cancelled: %s\n", event.OrderID)
	
	// Add business logic for order cancellation
	// For example: restore inventory, process refunds, etc.
	
	return nil
}

type KafkaConsumerService struct {
	consumer kafka.Consumer
	handler  OrderEventHandler
}

func NewKafkaConsumerService(consumer kafka.Consumer, handler OrderEventHandler) *KafkaConsumerService {
	return &KafkaConsumerService{
		consumer: consumer,
		handler:  handler,
	}
}

func (s *KafkaConsumerService) Start(ctx context.Context) error {
	return s.consumer.Start(ctx, func(event models.OrderEvent) error {
		return s.handler.HandleOrderEvent(ctx, event)
	})
}

func (s *KafkaConsumerService) Close() error {
	return s.consumer.Close()
}