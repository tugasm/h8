package middleware

import (
	"log/slog"
	"time"

	"github.com/labstack/echo/v4"
)

// Timing : contoh middleware buatan sendiri. Kode sebelum next(c) berjalan saat
// request masuk; kode sesudahnya berjalan saat respons kembali.
// Pemakaian (opsional) : e.Use(middleware.Timing)
func Timing(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		start := time.Now() // sebelum handler
		err := next(c)      // lanjut ke middleware/handler berikutnya
		slog.Debug("timing", "uri", c.Request().URL.Path, "elapsed", time.Since(start))
		return err // jangan ditelan
	}
}
