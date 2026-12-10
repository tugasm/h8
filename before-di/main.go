package main

import (
	"log"
	"ms-sentosa-loanapp/internal/handlers"
	"net/http"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	policyHandler := handlers.NewPolicyHandler()

	e.GET("/health-check", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	v1 := e.Group("/api/v1")
	v1.GET("/policies", policyHandler.GetAllPolicies)
	v1.POST("/policies", policyHandler.CreatePolicy)

	log.Fatal(e.Start(":8080"))
}
