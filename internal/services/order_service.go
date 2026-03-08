package services

import (
	"context"
	"fmt"
	"order-processing-system/internal/kafka"
	"order-processing-system/internal/models"
	"order-processing-system/internal/repositories"
	"time"

	"github.com/google/uuid"
)

type OrderService interface {
	CreateOrder(ctx context.Context, req models.CreateOrderRequest) (*models.OrderResponse, error)
	GetOrder(ctx context.Context, id string) (*models.OrderResponse, error)
	GetOrdersByCustomer(ctx context.Context, customerID string, limit, offset int) ([]*models.OrderResponse, error)
	UpdateOrderStatus(ctx context.Context, id string, status models.OrderStatus) error
	GetAllOrders(ctx context.Context, limit, offset int) ([]*models.OrderResponse, int64, error)
}

type orderService struct {
	orderRepo     repositories.OrderRepository
	orderItemRepo repositories.OrderItemRepository
	producer      kafka.Producer
}

func NewOrderService(orderRepo repositories.OrderRepository, orderItemRepo repositories.OrderItemRepository, producer kafka.Producer) OrderService {
	return &orderService{
		orderRepo:     orderRepo,
		orderItemRepo: orderItemRepo,
		producer:      producer,
	}
}

func (s *orderService) CreateOrder(ctx context.Context, req models.CreateOrderRequest) (*models.OrderResponse, error) {
	orderID := uuid.New().String()
	now := time.Now()

	// Calculate total amount
	var totalAmount float64
	orderItems := make([]models.OrderItem, len(req.Items))
	
	for i, item := range req.Items {
		subtotal := float64(item.Quantity) * item.UnitPrice
		totalAmount += subtotal
		
		orderItems[i] = models.OrderItem{
			ID:        uuid.New().String(),
			OrderID:   orderID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
			Subtotal:  subtotal,
			CreatedAt: now,
		}
	}

	order := &models.Order{
		ID:          orderID,
		CustomerID:  req.CustomerID,
		Status:      models.OrderStatusPending,
		TotalAmount: totalAmount,
		Currency:    req.Currency,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.orderRepo.Create(ctx, order, orderItems); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Publish order created event
	event := models.OrderEvent{
		Type:       "ORDER_CREATED",
		OrderID:    order.ID,
		CustomerID: order.CustomerID,
		Status:     order.Status,
		Timestamp:  now,
		Data: map[string]interface{}{
			"total_amount": totalAmount,
			"currency":     req.Currency,
			"items_count":  len(req.Items),
		},
	}

	if err := s.producer.PublishOrderEvent(ctx, event); err != nil {
		// Log error but don't fail the order creation
		fmt.Printf("Failed to publish order event: %v\n", err)
	}

	return s.buildOrderResponse(order, orderItems), nil
}

func (s *orderService) GetOrder(ctx context.Context, id string) (*models.OrderResponse, error) {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	items, err := s.orderItemRepo.GetByOrderID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %w", err)
	}

	return s.buildOrderResponseFromDB(order, items), nil
}

func (s *orderService) GetOrdersByCustomer(ctx context.Context, customerID string, limit, offset int) ([]*models.OrderResponse, error) {
	orders, err := s.orderRepo.GetByCustomerID(ctx, customerID, limit, offset)
	if err != nil {
		return nil, err
	}

	responses := make([]*models.OrderResponse, len(orders))
	for i, order := range orders {
		items, err := s.orderItemRepo.GetByOrderID(ctx, order.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get order items for order %s: %w", order.ID, err)
		}
		responses[i] = s.buildOrderResponseFromDB(order, items)
	}

	return responses, nil
}

func (s *orderService) UpdateOrderStatus(ctx context.Context, id string, status models.OrderStatus) error {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.orderRepo.UpdateStatus(ctx, id, status); err != nil {
		return err
	}

	// Publish order status updated event
	event := models.OrderEvent{
		Type:       "ORDER_STATUS_UPDATED",
		OrderID:    id,
		CustomerID: order.CustomerID,
		Status:     status,
		Timestamp:  time.Now(),
		Data: map[string]interface{}{
			"previous_status": order.Status,
			"new_status":       status,
		},
	}

	if err := s.producer.PublishOrderEvent(ctx, event); err != nil {
		// Log error but don't fail the status update
		fmt.Printf("Failed to publish order status update event: %v\n", err)
	}

	return nil
}

func (s *orderService) GetAllOrders(ctx context.Context, limit, offset int) ([]*models.OrderResponse, int64, error) {
	total, err := s.orderRepo.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	orders, err := s.orderRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]*models.OrderResponse, len(orders))
	for i, order := range orders {
		items, err := s.orderItemRepo.GetByOrderID(ctx, order.ID)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to get order items for order %s: %w", order.ID, err)
		}
		responses[i] = s.buildOrderResponseFromDB(order, items)
	}

	return responses, total, nil
}

func (s *orderService) buildOrderResponse(order *models.Order, items []models.OrderItem) *models.OrderResponse {
	itemResponses := make([]models.OrderItemResponse, len(items))
	for i, item := range items {
		itemResponses[i] = models.OrderItemResponse{
			ID:        item.ID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
			Subtotal:  item.Subtotal,
		}
	}

	return &models.OrderResponse{
		ID:          order.ID,
		CustomerID:  order.CustomerID,
		Status:      order.Status,
		TotalAmount: order.TotalAmount,
		Currency:    order.Currency,
		Items:       itemResponses,
		CreatedAt:   order.CreatedAt,
		UpdatedAt:   order.UpdatedAt,
	}
}

func (s *orderService) buildOrderResponseFromDB(order *models.Order, items []*models.OrderItem) *models.OrderResponse {
	itemResponses := make([]models.OrderItemResponse, len(items))
	for i, item := range items {
		itemResponses[i] = models.OrderItemResponse{
			ID:        item.ID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
			Subtotal:  item.Subtotal,
		}
	}

	return &models.OrderResponse{
		ID:          order.ID,
		CustomerID:  order.CustomerID,
		Status:      order.Status,
		TotalAmount: order.TotalAmount,
		Currency:    order.Currency,
		Items:       itemResponses,
		CreatedAt:   order.CreatedAt,
		UpdatedAt:   order.UpdatedAt,
	}
}