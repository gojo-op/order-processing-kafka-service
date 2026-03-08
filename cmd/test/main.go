package main

import (
	"fmt"
	"log"
	"net/http"
	"order-processing-system/internal/models"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// In-memory storage for testing
type InMemoryStore struct {
	orders map[string]*models.Order
	items  map[string][]models.OrderItem
	mu     sync.RWMutex
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		orders: make(map[string]*models.Order),
		items:  make(map[string][]models.OrderItem),
	}
}

func (s *InMemoryStore) CreateOrder(order *models.Order, items []models.OrderItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.orders[order.ID] = order
	s.items[order.ID] = items
	return nil
}

func (s *InMemoryStore) GetOrder(id string) (*models.Order, []models.OrderItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	order, exists := s.orders[id]
	if !exists {
		return nil, nil, fmt.Errorf("order not found")
	}
	
	items := s.items[id]
	return order, items, nil
}

func (s *InMemoryStore) GetOrdersByCustomer(customerID string) ([]*models.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var orders []*models.Order
	for _, order := range s.orders {
		if order.CustomerID == customerID {
			orders = append(orders, order)
		}
	}
	return orders, nil
}

func (s *InMemoryStore) GetAllOrders() ([]*models.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var orders []*models.Order
	for _, order := range s.orders {
		orders = append(orders, order)
	}
	return orders, nil
}

func (s *InMemoryStore) UpdateOrderStatus(id string, status models.OrderStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	order, exists := s.orders[id]
	if !exists {
		return fmt.Errorf("order not found")
	}
	
	order.Status = status
	order.UpdatedAt = time.Now()
	return nil
}

// Simple service for testing
type TestOrderService struct {
	store *InMemoryStore
}

func NewTestOrderService(store *InMemoryStore) *TestOrderService {
	return &TestOrderService{store: store}
}

func (s *TestOrderService) CreateOrder(req models.CreateOrderRequest) (*models.OrderResponse, error) {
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
	
	if err := s.store.CreateOrder(order, orderItems); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}
	
	return buildOrderResponse(order, orderItems), nil
}

func (s *TestOrderService) GetOrder(id string) (*models.OrderResponse, error) {
	order, items, err := s.store.GetOrder(id)
	if err != nil {
		return nil, err
	}
	
	return buildOrderResponse(order, items), nil
}

func (s *TestOrderService) GetOrdersByCustomer(customerID string) ([]*models.OrderResponse, error) {
	orders, err := s.store.GetOrdersByCustomer(customerID)
	if err != nil {
		return nil, err
	}
	
	var responses []*models.OrderResponse
	for _, order := range orders {
		_, items, _ := s.store.GetOrder(order.ID)
		responses = append(responses, buildOrderResponse(order, items))
	}
	
	return responses, nil
}

func (s *TestOrderService) GetAllOrders() ([]*models.OrderResponse, error) {
	orders, err := s.store.GetAllOrders()
	if err != nil {
		return nil, err
	}
	
	var responses []*models.OrderResponse
	for _, order := range orders {
		_, items, _ := s.store.GetOrder(order.ID)
		responses = append(responses, buildOrderResponse(order, items))
	}
	
	return responses, nil
}

func (s *TestOrderService) UpdateOrderStatus(id string, status models.OrderStatus) error {
	return s.store.UpdateOrderStatus(id, status)
}

func buildOrderResponse(order *models.Order, items []models.OrderItem) *models.OrderResponse {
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

// Test handlers
type TestOrderHandler struct {
	service *TestOrderService
}

func NewTestOrderHandler(service *TestOrderService) *TestOrderHandler {
	return &TestOrderHandler{service: service}
}

func (h *TestOrderHandler) CreateOrder(c *gin.Context) {
	var req models.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
			Time:    time.Now(),
		})
		return
	}
	
	order, err := h.service.CreateOrder(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to create order",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
			Time:    time.Now(),
		})
		return
	}
	
	c.JSON(http.StatusCreated, models.SuccessResponse{
		Data:    order,
		Message: "Order created successfully",
		Code:    http.StatusCreated,
		Time:    time.Now(),
	})
}

func (h *TestOrderHandler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid order ID",
			Message: "Order ID is required",
			Code:    http.StatusBadRequest,
			Time:    time.Now(),
		})
		return
	}
	
	order, err := h.service.GetOrder(id)
	if err != nil {
		if err.Error() == "order not found" {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "Order not found",
				Message: "Order with the given ID does not exist",
				Code:    http.StatusNotFound,
				Time:    time.Now(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to get order",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
			Time:    time.Now(),
		})
		return
	}
	
	c.JSON(http.StatusOK, models.SuccessResponse{
		Data:    order,
		Message: "Order retrieved successfully",
		Code:    http.StatusOK,
		Time:    time.Now(),
	})
}

func (h *TestOrderHandler) GetOrdersByCustomer(c *gin.Context) {
	customerID := c.Param("customerId")
	if customerID == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid customer ID",
			Message: "Customer ID is required",
			Code:    http.StatusBadRequest,
			Time:    time.Now(),
		})
		return
	}
	
	orders, err := h.service.GetOrdersByCustomer(customerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to get orders",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
			Time:    time.Now(),
		})
		return
	}
	
	c.JSON(http.StatusOK, models.SuccessResponse{
		Data:    orders,
		Message: "Orders retrieved successfully",
		Code:    http.StatusOK,
		Time:    time.Now(),
	})
}

func (h *TestOrderHandler) UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid order ID",
			Message: "Order ID is required",
			Code:    http.StatusBadRequest,
			Time:    time.Now(),
		})
		return
	}
	
	var req models.UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
			Time:    time.Now(),
		})
		return
	}
	
	if err := h.service.UpdateOrderStatus(id, req.Status); err != nil {
		if err.Error() == "order not found" {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "Order not found",
				Message: "Order with the given ID does not exist",
				Code:    http.StatusNotFound,
				Time:    time.Now(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to update order status",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
			Time:    time.Now(),
		})
		return
	}
	
	c.JSON(http.StatusOK, models.SuccessResponse{
		Data:    nil,
		Message: "Order status updated successfully",
		Code:    http.StatusOK,
		Time:    time.Now(),
	})
}

func (h *TestOrderHandler) GetAllOrders(c *gin.Context) {
	orders, err := h.service.GetAllOrders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to get orders",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
			Time:    time.Now(),
		})
		return
	}
	
	c.JSON(http.StatusOK, models.SuccessResponse{
		Data:    orders,
		Message: "Orders retrieved successfully",
		Code:    http.StatusOK,
		Time:    time.Now(),
	})
}

func main() {
	log.Println("Starting Order Processing System (Test Mode)...")
	
	// Initialize in-memory store and service
	store := NewInMemoryStore()
	service := NewTestOrderService(store)
	handler := NewTestOrderHandler(service)
	
	// Set up Gin router
	router := gin.Default()
	
	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
			"mode":   "test",
		})
	})
	
	// API routes
	api := router.Group("/api/v1")
	{
		// Order routes
		orders := api.Group("/orders")
		{
			orders.POST("", handler.CreateOrder)
			orders.GET("", handler.GetAllOrders)
			orders.GET("/:id", handler.GetOrder)
			orders.PUT("/:id/status", handler.UpdateOrderStatus)
		}
		
		// Customer order routes
		customers := api.Group("/customers")
		{
			customers.GET("/:customerId/orders", handler.GetOrdersByCustomer)
		}
	}
	
	// Start server
	port := ":8080"
	log.Printf("Server starting on port %s (Test Mode - No external dependencies required)", port)
	log.Println("Available endpoints:")
	log.Println("  GET  /health")
	log.Println("  POST /api/v1/orders")
	log.Println("  GET  /api/v1/orders")
	log.Println("  GET  /api/v1/orders/:id")
	log.Println("  PUT  /api/v1/orders/:id/status")
	log.Println("  GET  /api/v1/customers/:customerId/orders")
	
	if err := router.Run(port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}