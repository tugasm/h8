package transport

import (
	"day-2/config"
	"day-2/internal/handlers"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
)

type HTTP struct {
	Router *echo.Echo
}

func ProvideHttp(cfg *config.Config, logger *slog.Logger, policyHandler *handlers.PolicyHandler) *HTTP {
	e := echo.New()

	e.GET("/health-check", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	v1 := e.Group("/api/v1")
	v1.GET("/policies", policyHandler.GetAllPolicies)
	v1.POST("/policies", policyHandler.CreatePolicy)

	return &HTTP{Router: e}
}
