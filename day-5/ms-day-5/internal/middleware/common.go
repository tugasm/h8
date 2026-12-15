package middleware

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

const (
	headerIdempotencyKey = "Idempotency-Key" // dipakai sesi 6
	corsMaxAge           = 10 * time.Minute  // browser meng-cache hasil preflight
)

// Cors : origin disebut eksplisit dari env/env.yml (cors.allowOrigins), bukan "*".
// Preflight OPTIONS dijawab 204; origin tak terdaftar tidak mendapat Access-Control-Allow-Origin.
func Cors(allowOrigins []string) echo.MiddlewareFunc {
	return echomw.CORSWithConfig(echomw.CORSConfig{
		AllowOrigins: allowOrigins,
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete},
		AllowHeaders: []string{
			echo.HeaderContentType,
			echo.HeaderAuthorization, // sesi 7
			echo.HeaderXRequestID,
			headerIdempotencyKey,
		},
		ExposeHeaders: []string{echo.HeaderXRequestID}, // agar JS bisa menampilkan ID saat error
		MaxAge:        int(corsMaxAge.Seconds()),
	})
}
