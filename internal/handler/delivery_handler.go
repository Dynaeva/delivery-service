package handler

import (
	"delivery-service/internal/model"
	"net/http"

	"delivery-service/internal/service"

	"github.com/gin-gonic/gin"
)

type DeliveryHandler struct {

	// service слой
	Service *service.DeliveryService
}

// CreateDelivery godoc
// @Summary Create delivery
// @Description Create new delivery
// @Tags delivery
// @Accept json
// @Produce json
// @Param delivery body model.Delivery true "Delivery data"
// @Success 200 {object} map[string]interface{}
// @Router /delivery/create [post]

// CreateDelivery создание доставки
func (h *DeliveryHandler) CreateDelivery(c *gin.Context) {

	// создаем пустую delivery
	var delivery model.Delivery

	// читаем JSON
	if err := c.ShouldBindJSON(&delivery); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid json",
		})

		return
	}

	err := h.Service.CreateDelivery(delivery)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	// ответ
	c.JSON(http.StatusOK, gin.H{
		"message":  "delivery created",
		"delivery": delivery,
	})
}

// GetDeliveries получение всех доставок
func (h *DeliveryHandler) GetDeliveries(
	c *gin.Context,
) {

	// получаем доставки
	deliveries, err := h.Service.GetAllDeliveries()

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	// отправляем JSON
	c.JSON(http.StatusOK, gin.H{
		"deliveries": deliveries,
	})
}

// UpdateStatus обновление статуса доставки
func (h *DeliveryHandler) UpdateStatus(
	c *gin.Context,
) {

	// request body
	var request model.UpdateStatusRequest

	// читаем JSON
	if err := c.ShouldBindJSON(&request); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid json",
		})

		return
	}

	// обновляем статус
	err := h.Service.UpdateDeliveryStatus(
		request.ID,
		request.Status,
	)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	// ответ
	c.JSON(http.StatusOK, gin.H{
		"message": "status updated",
	})
}
