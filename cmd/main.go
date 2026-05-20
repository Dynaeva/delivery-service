package main

import (
	"delivery-service/internal/database"
	"delivery-service/internal/handler"
	"delivery-service/internal/logger"

	"delivery-service/internal/repository"

	"delivery-service/internal/service"

	"delivery-service/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "delivery-service/docs"
)

// @title Delivery Service API
// @version 1.0
// @description Delivery microservice
// @host localhost:8081
// @BasePath /

func main() {

	// запускаем logger
	logger.InitLogger()

	// подключаем PostgreSQL
	db, err := database.ConnectDB()

	// если ошибка
	if err != nil {
		panic(err)
	}

	// создаем router
	router := gin.Default()

	// handler доставки
	deliveryRepo := repository.DeliveryRepository{
		DB: db,
	}

	deliveryService := service.DeliveryService{
		Repo: &deliveryRepo,
	}

	deliveryHandler := handler.DeliveryHandler{
		Service: &deliveryService,
	}

	// ping endpoint
	router.GET("/ping", func(c *gin.Context) {

		c.JSON(200, gin.H{
			"message": "delivery pong",
		})
	})

	// создание доставки
	router.POST(
		"/delivery/create",
		middleware.AuthMiddleware(),
		deliveryHandler.CreateDelivery,
	)

	// получить все доставки
	router.GET(
		"/deliveries",
		deliveryHandler.GetDeliveries,
	)

	// обновление статуса
	router.PATCH(
		"/delivery/status",
		middleware.AuthMiddleware(),
		deliveryHandler.UpdateStatus,
	)

	router.GET(
		"/swagger/*any",
		ginSwagger.WrapHandler(
			swaggerFiles.Handler,
		),
	)

	// запуск сервера
	router.Run(":8081")
}
