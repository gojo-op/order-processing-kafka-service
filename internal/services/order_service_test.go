package services

import (
	"context"
	"order-processing-system/internal/models"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock implementations
type mockOrderRepository struct {
	mock.Mock
}

func (m *mockOrderRepository) Create(ctx context.Context, order *models.Order, items []models.OrderItem) error {
	args := m.Called(ctx, order, items)
	return args.Error(0)
}

func (m *mockOrderRepository) GetByID(ctx context.Context, id string) (*models.Order, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Order), args.Error(1)
}

func (m *mockOrderRepository) GetByCustomerID(ctx context.Context, customerID string, limit, offset int) ([]*models.Order, error) {
	args := m.Called(ctx, customerID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Order), args.Error(1)
}

func (m *mockOrderRepository) UpdateStatus(ctx context.Context, id string, status models.OrderStatus) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *mockOrderRepository) GetAll(ctx context.Context, limit, offset int) ([]*models.Order, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Order), args.Error(1)
}

func (m *mockOrderRepository) Count(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockOrderRepository) CountByCustomerID(ctx context.Context, customerID string) (int64, error) {
	args := m.Called(ctx, customerID)
	return args.Get(0).(int64), args.Error(1)
}

type mockOrderItemRepository struct {
	mock.Mock
}

func (m *mockOrderItemRepository) GetByOrderID(ctx context.Context, orderID string) ([]*models.OrderItem, error) {
	args := m.Called(ctx, orderID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.OrderItem), args.Error(1)
}

func (m *mockOrderItemRepository) Create(ctx context.Context, item *models.OrderItem) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

type mockKafkaProducer struct {
	mock.Mock
}

func (m *mockKafkaProducer) PublishOrderEvent(ctx context.Context, event models.OrderEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *mockKafkaProducer) Close() error {
	args := m.Called()
	return args.Error(0)
}

// Test cases
func TestOrderService_CreateOrder(t *testing.T) {
	mockOrderRepo := new(mockOrderRepository)
	mockOrderItemRepo := new(mockOrderItemRepository)
	mockProducer := new(mockKafkaProducer)

	service := NewOrderService(mockOrderRepo, mockOrderItemRepo, mockProducer)

	req := models.CreateOrderRequest{
		CustomerID: "customer-123",
		Currency:   "USD",
		Items: []models.CreateOrderItemRequest{
			{
				ProductID: "product-456",
				Quantity:  2,
				UnitPrice: 29.99,
			},
		},
	}

	mockOrderRepo.On("Create", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	mockProducer.On("PublishOrderEvent", mock.Anything, mock.Anything).Return(nil)

	order, err := service.CreateOrder(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, "customer-123", order.CustomerID)
	assert.Equal(t, models.OrderStatusPending, order.Status)
	assert.Equal(t, "USD", order.Currency)
	assert.Len(t, order.Items, 1)
	assert.Equal(t, 59.98, order.TotalAmount)

	mockOrderRepo.AssertExpectations(t)
	mockProducer.AssertExpectations(t)
}

func TestOrderService_GetOrder(t *testing.T) {
	mockOrderRepo := new(mockOrderRepository)
	mockOrderItemRepo := new(mockOrderItemRepository)
	mockProducer := new(mockKafkaProducer)

	service := NewOrderService(mockOrderRepo, mockOrderItemRepo, mockProducer)

	orderID := "order-123"
	expectedOrder := &models.Order{
		ID:          orderID,
		CustomerID:  "customer-123",
		Status:      models.OrderStatusPending,
		TotalAmount: 59.98,
		Currency:    "USD",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	expectedItems := []*models.OrderItem{
		{
			ID:        "item-456",
			OrderID:   orderID,
			ProductID: "product-456",
			Quantity:  2,
			UnitPrice: 29.99,
			Subtotal:  59.98,
			CreatedAt: time.Now(),
		},
	}

	mockOrderRepo.On("GetByID", mock.Anything, orderID).Return(expectedOrder, nil)
	mockOrderItemRepo.On("GetByOrderID", mock.Anything, orderID).Return(expectedItems, nil)

	order, err := service.GetOrder(context.Background(), orderID)

	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, orderID, order.ID)
	assert.Equal(t, "customer-123", order.CustomerID)
	assert.Len(t, order.Items, 1)

	mockOrderRepo.AssertExpectations(t)
	mockOrderItemRepo.AssertExpectations(t)
}

func TestOrderService_UpdateOrderStatus(t *testing.T) {
	mockOrderRepo := new(mockOrderRepository)
	mockOrderItemRepo := new(mockOrderItemRepository)
	mockProducer := new(mockKafkaProducer)

	service := NewOrderService(mockOrderRepo, mockOrderItemRepo, mockProducer)

	orderID := "order-123"
	expectedOrder := &models.Order{
		ID:          orderID,
		CustomerID:  "customer-123",
		Status:      models.OrderStatusPending,
		TotalAmount: 59.98,
		Currency:    "USD",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockOrderRepo.On("GetByID", mock.Anything, orderID).Return(expectedOrder, nil)
	mockOrderRepo.On("UpdateStatus", mock.Anything, orderID, models.OrderStatusProcessing).Return(nil)
	mockProducer.On("PublishOrderEvent", mock.Anything, mock.Anything).Return(nil)

	err := service.UpdateOrderStatus(context.Background(), orderID, models.OrderStatusProcessing)

	assert.NoError(t, err)

	mockOrderRepo.AssertExpectations(t)
	mockProducer.AssertExpectations(t)
}