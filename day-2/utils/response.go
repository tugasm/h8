package utils

import (
	loanErr "day-2/internal/error"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Response[T any] struct {
	ResponseCode    string `json:"responseCode"`
	ResponseMessage string `json:"responseMessage"`
	Data            T      `json:"data"`
}

func RespCode(status int, caseCode string) string {
	return fmt.Sprintf("%d%s%s", status, "01", caseCode)
}

func RespondError(c echo.Context, err error) error {
	status, code, msg := loanErr.ResolveError(err)
	if status >= http.StatusInternalServerError {
		slog.Error("unexpected error", "error", err)
	}
	return c.JSON(status, Response[any]{
		ResponseCode:    code,
		ResponseMessage: msg,
	})
}

func RespondOK[T any](c echo.Context, status int, data T) error {
	res := Response[T]{
		ResponseCode:    "2000000",
		ResponseMessage: "Success",
		Data:            data,
	}

	if status == http.StatusCreated {
		res.ResponseCode = "2010000"
	}

	return c.JSON(status, res)
}
