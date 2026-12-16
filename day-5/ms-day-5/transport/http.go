package transport

import (
	"log/slog"
	"ms-day-5/config"
	"ms-day-5/internal/handlers"
	"ms-day-5/internal/middleware"
	"ms-day-5/utils"
	"net/http"

	_ "ms-day-5/docs"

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
func ProvideHttp(cfg *config.Config, logger *slog.Logger, policyHandler *handlers.PolicyHandler, loanHandler *handlers.LoanHandler, eventHandler *handlers.EventHandler) *HTTP {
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

	v1.POST("/loan", loanHandler.CreateLoan)
	v1.GET("/events/loans", eventHandler.StreamLoanEvents)

	return &HTTP{Router: e}
}
