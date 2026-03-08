package handlers

import (
	"net/http"
	"order-processing-system/internal/models"
	"order-processing-system/internal/services"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	service services.OrderService
}

func NewOrderHandler(service services.OrderService) *OrderHandler {
	return &OrderHandler{
		service: service,
	}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req models.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
			Time:    getCurrentTime(),
		})
		return
	}

	order, err := h.service.CreateOrder(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to create order",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
			Time:    getCurrentTime(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.SuccessResponse{
		Data:    order,
		Message: "Order created successfully",
		Code:    http.StatusCreated,
		Time:    getCurrentTime(),
	})
}

func (h *OrderHandler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid order ID",
			Message: "Order ID is required",
			Code:    http.StatusBadRequest,
			Time:    getCurrentTime(),
		})
		return
	}

	order, err := h.service.GetOrder(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "order not found" {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "Order not found",
				Message: "Order with the given ID does not exist",
				Code:    http.StatusNotFound,
				Time:    getCurrentTime(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to get order",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
			Time:    getCurrentTime(),
		})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Data:    order,
		Message: "Order retrieved successfully",
		Code:    http.StatusOK,
		Time:    getCurrentTime(),
	})
}

func (h *OrderHandler) GetOrdersByCustomer(c *gin.Context) {
	customerID := c.Param("customerId")
	if customerID == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid customer ID",
			Message: "Customer ID is required",
			Code:    http.StatusBadRequest,
			Time:    getCurrentTime(),
		})
		return
	}

	page := getPage(c.DefaultQuery("page", "1"))
	pageSize := getPageSize(c.DefaultQuery("page_size", "10"))

	orders, err := h.service.GetOrdersByCustomer(c.Request.Context(), customerID, pageSize, (page-1)*pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to get orders",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
			Time:    getCurrentTime(),
		})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Data:    orders,
		Message: "Orders retrieved successfully",
		Code:    http.StatusOK,
		Time:    getCurrentTime(),
	})
}

func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid order ID",
			Message: "Order ID is required",
			Code:    http.StatusBadRequest,
			Time:    getCurrentTime(),
		})
		return
	}

	var req models.UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
			Time:    getCurrentTime(),
		})
		return
	}

	if err := h.service.UpdateOrderStatus(c.Request.Context(), id, req.Status); err != nil {
		if err.Error() == "order not found" {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "Order not found",
				Message: "Order with the given ID does not exist",
				Code:    http.StatusNotFound,
				Time:    getCurrentTime(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to update order status",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
			Time:    getCurrentTime(),
		})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Data:    nil,
		Message: "Order status updated successfully",
		Code:    http.StatusOK,
		Time:    getCurrentTime(),
	})
}

func (h *OrderHandler) GetAllOrders(c *gin.Context) {
	page := getPage(c.DefaultQuery("page", "1"))
	pageSize := getPageSize(c.DefaultQuery("page_size", "10"))

	orders, total, err := h.service.GetAllOrders(c.Request.Context(), pageSize, (page-1)*pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to get orders",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
			Time:    getCurrentTime(),
		})
		return
	}

	totalPages := (int(total) + pageSize - 1) / pageSize

	c.JSON(http.StatusOK, models.SuccessResponse{
		Data: models.PaginationResponse{
			Data:       orders,
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
		Message: "Orders retrieved successfully",
		Code:    http.StatusOK,
		Time:    getCurrentTime(),
	})
}

func getPage(pageStr string) int {
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		return 1
	}
	return page
}

func getPageSize(pageSizeStr string) int {
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		return 10
	}
	return pageSize
}