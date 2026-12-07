package middleware

import (
	"log/slog"

	"ms-sentosa-loanapp/internal/shared"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

// RequestLogger : satu baris log JSON (slog) per request : method, uri, status, latency,
// plus request_id dan service dari logger di context.
func RequestLogger() echo.MiddlewareFunc {
	return echomw.RequestLoggerWithConfig(echomw.RequestLoggerConfig{
		LogStatus: true, LogURI: true, LogMethod: true, LogLatency: true, LogError: true,
		HandleError: true, // error diteruskan ke HTTPErrorHandler dulu agar status yang dicatat benar
		LogValuesFunc: func(c echo.Context, v echomw.RequestLoggerValues) error {
			ctx := c.Request().Context()
			attrs := []slog.Attr{
				slog.String("method", v.Method), slog.String("uri", v.URI),
				slog.Int("status", v.Status), slog.Duration("latency", v.Latency),
			}
			if v.Error != nil {
				attrs = append(attrs, slog.String("error", v.Error.Error()))
			}
			shared.Log(ctx).LogAttrs(ctx, slog.LevelInfo, "request", attrs...)
			return nil
		},
	})
}
