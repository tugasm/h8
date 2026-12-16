package handlers

import (
	"net/http"

	"ms-day-4/internal/domain"
	"ms-day-4/internal/dto"
	"ms-day-4/utils"

	"github.com/labstack/echo/v4"
)

type NotificationHandler struct {
	usecase domain.NotificationUsecase
}

func NewNotificationHandler(usecase domain.NotificationUsecase) *NotificationHandler {
	return &NotificationHandler{usecase: usecase}
}

// GetAllNotifications : riwayat pengiriman konfirmasi (data internal Notification).
func (h *NotificationHandler) GetAllNotifications(c echo.Context) error {
	items, err := h.usecase.List(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError).WithInternal(err)
	}
	res := utils.Response[[]dto.NotificationResponse]{Data: items}
	res.SetToSuccess()
	return c.JSON(http.StatusOK, res)
}
