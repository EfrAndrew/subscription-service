package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"subscription-service/internal/domain"
	"subscription-service/internal/service"
)

type SubscriptionHandler struct {
	service *service.SubscriptionService
}

func NewSubscriptionHandler(service *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{service: service}
}

// CreateSubscription создает новую подписку
// @Summary Создать подписку
// @Description Создает новую запись о подписке пользователя
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param input body domain.CreateSubscriptionRequest true "Данные подписки"
// @Success 201 {object} domain.Subscription
// @Failure 400 {object} domain.ErrorResponse
// @Failure 500 {object} domain.ErrorResponse
// @Router /subscriptions [post]
func (h *SubscriptionHandler) CreateSubscription(c *gin.Context) {
	var req domain.CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		zap.L().Warn("Invalid request body", zap.Error(err))
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Error: "Invalid request body: " + err.Error()})
		return
	}

	// Валидация
	if req.Price <= 0 {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Error: "Price must be greater than 0"})
		return
	}

	if _, err := uuid.Parse(req.UserID); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Error: "Invalid user_id format"})
		return
	}

	subscription, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		zap.L().Error("Failed to create subscription", zap.Error(err))
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, subscription)
}

// GetSubscription получает подписку по ID
// @Summary Получить подписку
// @Description Получает информацию о подписке по её ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "ID подписки"
// @Success 200 {object} domain.Subscription
// @Failure 400 {object} domain.ErrorResponse
// @Failure 404 {object} domain.ErrorResponse
// @Failure 500 {object} domain.ErrorResponse
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) GetSubscription(c *gin.Context) {
	id := c.Param("id")

	subscription, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "subscription not found" {
			c.JSON(http.StatusNotFound, domain.ErrorResponse{Error: "Subscription not found"})
			return
		}
		zap.L().Error("Failed to get subscription", zap.Error(err))
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, subscription)
}

// UpdateSubscription обновляет подписку
// @Summary Обновить подписку
// @Description Обновляет информацию о подписке
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "ID подписки"
// @Param input body domain.UpdateSubscriptionRequest true "Обновляемые данные"
// @Success 200 {object} domain.Subscription
// @Failure 400 {object} domain.ErrorResponse
// @Failure 404 {object} domain.ErrorResponse
// @Failure 500 {object} domain.ErrorResponse
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) UpdateSubscription(c *gin.Context) {
	id := c.Param("id")

	var req domain.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		zap.L().Warn("Invalid request body", zap.Error(err))
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Error: "Invalid request body: " + err.Error()})
		return
	}

	// Валидация
	if req.Price != nil && *req.Price <= 0 {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Error: "Price must be greater than 0"})
		return
	}

	subscription, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		if err.Error() == "subscription not found" {
			c.JSON(http.StatusNotFound, domain.ErrorResponse{Error: "Subscription not found"})
			return
		}
		zap.L().Error("Failed to update subscription", zap.Error(err))
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, subscription)
}

// DeleteSubscription удаляет подписку
// @Summary Удалить подписку
// @Description Удаляет подписку по её ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "ID подписки"
// @Success 204
// @Failure 400 {object} domain.ErrorResponse
// @Failure 404 {object} domain.ErrorResponse
// @Failure 500 {object} domain.ErrorResponse
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) DeleteSubscription(c *gin.Context) {
	id := c.Param("id")

	err := h.service.Delete(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "subscription not found" {
			c.JSON(http.StatusNotFound, domain.ErrorResponse{Error: "Subscription not found"})
			return
		}
		zap.L().Error("Failed to delete subscription", zap.Error(err))
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Error: err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// ListSubscriptions получает список подписок с фильтрацией
// @Summary Список подписок
// @Description Получает список подписок с возможностью фильтрации
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param user_id query string false "Фильтр по ID пользователя"
// @Param service_name query string false "Фильтр по названию сервиса"
// @Param start_date query string false "Фильтр по дате начала (YYYY-MM-DD или MM-YYYY)"
// @Param end_date query string false "Фильтр по дате окончания (YYYY-MM-DD или MM-YYYY)"
// @Param limit query int false "Лимит записей (по умолчанию 100)"
// @Param offset query int false "Смещение"
// @Success 200 {array} domain.Subscription
// @Failure 400 {object} domain.ErrorResponse
// @Failure 500 {object} domain.ErrorResponse
// @Router /subscriptions [get]
func (h *SubscriptionHandler) ListSubscriptions(c *gin.Context) {
	var filter domain.SubscriptionFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		zap.L().Warn("Invalid query parameters", zap.Error(err))
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Error: "Invalid query parameters: " + err.Error()})
		return
	}

	subscriptions, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		zap.L().Error("Failed to list subscriptions", zap.Error(err))
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, subscriptions)
}

// GetSummary получает суммарную стоимость подписок
// @Summary Суммарная стоимость
// @Description Рассчитывает суммарную стоимость подписок за период с фильтрацией
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param user_id query string false "Фильтр по ID пользователя"
// @Param service_name query string false "Фильтр по названию сервиса"
// @Param month query string false "Месяц (MM)"
// @Param year query int false "Год (YYYY)"
// @Success 200 {object} domain.SummaryResponse
// @Failure 400 {object} domain.ErrorResponse
// @Failure 500 {object} domain.ErrorResponse
// @Router /subscriptions/summary [get]
func (h *SubscriptionHandler) GetSummary(c *gin.Context) {
	var filter domain.SummaryRequest
	if err := c.ShouldBindQuery(&filter); err != nil {
		zap.L().Warn("Invalid query parameters", zap.Error(err))
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Error: "Invalid query parameters: " + err.Error()})
		return
	}

	summary, err := h.service.GetSummary(c.Request.Context(), filter)
	if err != nil {
		zap.L().Error("Failed to get summary", zap.Error(err))
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, summary)
}