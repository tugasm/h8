package middleware

import (
	"log/slog"

	"ms-sentosa-loanapp/internal/shared"

	"github.com/labstack/echo/v4"
)

// ContextLogger dipasang SETELAH middleware RequestID : membaca ID dari header respons,
// lalu menaruh request ID dan logger ber-request_id ke context request.
func ContextLogger(base *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			rid := c.Response().Header().Get(echo.HeaderXRequestID)
			ctx := shared.WithRequestID(c.Request().Context(), rid)
			ctx = shared.WithLogger(ctx, base.With("request_id", rid))
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	}
}
