package transport

import (
	"net/http"

	"ms-day-4/internal/handlers"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

type HTTP struct {
	Router *echo.Echo
}

// ProvideHttp : Notification tidak punya API bisnis; pekerjaan utamanya di worker.
// HTTP hanya untuk health-check dan melihat riwayat pengiriman.
func ProvideHttp(notificationHandler *handlers.NotificationHandler) *HTTP {
	e := echo.New()
	e.HideBanner = true
	e.Use(echomw.Recover(), echomw.RequestID())

	e.GET("/health-check", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "UP"})
	})
	v1 := e.Group("/api/v1")
	v1.GET("/notifications", notificationHandler.GetAllNotifications)

	return &HTTP{Router: e}
}
