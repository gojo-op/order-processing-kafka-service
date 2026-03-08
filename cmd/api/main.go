package main

import (
	"context"
	"log"
	"net/http"
	"order-processing-system/internal/config"
	"order-processing-system/internal/database"
	"order-processing-system/internal/handlers"
	"order-processing-system/internal/kafka"
	"order-processing-system/internal/middleware"
	"order-processing-system/internal/repositories"
	"order-processing-system/internal/services"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatal("Configuration validation failed:", err)
	}

	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	// Initialize database
	db, err := database.NewConnection(&cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Initialize repositories
	orderRepo := repositories.NewOrderRepository(db.DB)
	orderItemRepo := repositories.NewOrderItemRepository(db.DB)

	// Initialize Kafka producer
	producer, err := kafka.NewProducer(&cfg.Kafka)
	if err != nil {
		log.Fatal("Failed to create Kafka producer:", err)
	}
	defer producer.Close()

	// Initialize services
	orderService := services.NewOrderService(orderRepo, orderItemRepo, producer)
	orderEventHandler := services.NewOrderEventHandler(orderRepo)

	// Initialize Kafka consumer
	consumer, err := kafka.NewConsumer(&cfg.Kafka)
	if err != nil {
		log.Fatal("Failed to create Kafka consumer:", err)
	}
	defer consumer.Close()

	// Start Kafka consumer in background
	kafkaConsumerService := services.NewKafkaConsumerService(consumer, orderEventHandler)
	go func() {
		ctx := context.Background()
		if err := kafkaConsumerService.Start(ctx); err != nil {
			log.Printf("Kafka consumer error: %v", err)
		}
	}()

	// Initialize handlers
	orderHandler := handlers.NewOrderHandler(orderService)

	// Initialize Gin router
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.LoggingMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.ErrorHandlingMiddleware())

	// Health check endpoint
	router.GET("/health", handlers.HealthCheck)

	// API routes
	api := router.Group("/api/v1")
	{
		// Order routes
		orders := api.Group("/orders")
		{
			orders.POST("", orderHandler.CreateOrder)
			orders.GET("", orderHandler.GetAllOrders)
			orders.GET("/:id", orderHandler.GetOrder)
			orders.PUT("/:id/status", orderHandler.UpdateOrderStatus)
		}

		// Customer order routes
		customers := api.Group("/customers")
		{
			customers.GET("/:customerId/orders", orderHandler.GetOrdersByCustomer)
		}
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on port %s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server:", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}