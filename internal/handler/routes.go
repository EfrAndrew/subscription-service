package handler

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
	"subscription-service/internal/service"
)

func SetupRouter(service *service.SubscriptionService) *gin.Engine {
	router := gin.Default()

	// Middleware для логирования
	router.Use(func(c *gin.Context) {
		zap.L().Info("HTTP Request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("ip", c.ClientIP()),
		)
		c.Next()
	})

	// Middleware для обработки паники
	router.Use(gin.Recovery())

	handler := NewSubscriptionHandler(service)

	// Swagger документация
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		subscriptions := v1.Group("/subscriptions")
		{
			subscriptions.POST("", handler.CreateSubscription)
			subscriptions.GET("", handler.ListSubscriptions)
			subscriptions.GET("/summary", handler.GetSummary)
			subscriptions.GET("/:id", handler.GetSubscription)
			subscriptions.PUT("/:id", handler.UpdateSubscription)
			subscriptions.DELETE("/:id", handler.DeleteSubscription)
		}
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"service": "subscription-service",
		})
	})

	return router
}