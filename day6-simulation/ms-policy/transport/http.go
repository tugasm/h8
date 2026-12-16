package transport

import (
	"log/slog"
	"ms-policy/config"
	"ms-policy/internal/handlers"
	"ms-policy/internal/middleware"
	"ms-policy/utils"
	"net/http"

	_ "ms-policy/docs"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
)

type HTTP struct {
	Router *echo.Echo
}

// @title Policy API Documentation
// @version 1.0
// @description This is a sample server H8 server.

// @host localhost:8082
// @BasePath /
func ProvideHttp(cfg *config.Config, logger *slog.Logger, policyHandler *handlers.PolicyHandler) *HTTP {
	e := echo.New()
	e.Validator = utils.NewRequestValidator()
	e.Use(
		echomw.Recover(),
		echomw.RequestID(),
		middleware.ContextLogger(logger),
		middleware.RequestLogger(),
		echomw.BodyLimit("1M"),
		middleware.Cors(cfg.Cors.AllowOrigins),
		echomw.RateLimiter(echomw.NewRateLimiterMemoryStore(20)),
	)

	e.GET("/health-check", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	e.GET("/swagger/*", echoSwagger.WrapHandler)
	v1 := e.Group("/api/v1")
	v1.GET("/policies", policyHandler.GetAllPolicies)
	v1.POST("/policies", policyHandler.CreatePolicy)
	v1.GET("/policies/:id", policyHandler.GetPolicy)
	v1.PUT("/policies/:id", policyHandler.UpdatePolicy)
	v1.GET("/policies/by-number/:policyNo", policyHandler.GetPolicyByNo)

	return &HTTP{Router: e}
}
