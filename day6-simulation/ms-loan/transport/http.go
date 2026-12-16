package transport

import (
	"log/slog"
	"ms-loan/config"
	"ms-loan/internal/handlers"
	"ms-loan/internal/middleware"
	"ms-loan/utils"
	"net/http"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

type HTTP struct {
	Router *echo.Echo
}

func ProvideHttp(cfg *config.Config, logger *slog.Logger, loanHandler *handlers.LoanHandler, eventHandler *handlers.EventHandler) *HTTP {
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
	v1 := e.Group("/api/v1")
	v1.POST("/loans", loanHandler.CreateLoan)
	v1.GET("/events/loans", eventHandler.StreamLoanEvents)

	return &HTTP{Router: e}
}
