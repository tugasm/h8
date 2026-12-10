package utils

import (
	"fmt"
	"log/slog"
	loanErr "ms-day-4/internal/error"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Response[T any] struct {
	ResponseCode    string `json:"responseCode"`
	ResponseMessage string `json:"responseMessage"`
	Data            T      `json:"data"`
	Metadata        any    `json:"metadata, omitempty"`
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

func RespondBadRequest(c echo.Context, err error) error {
	var metadata any
	if field := ValidationErrors(err); field != nil {
		metadata = map[string]any{"errors": field}
	}
	return SendErrorCode(c, http.StatusBadRequest, RespCode(http.StatusBadRequest, "00"), "Payload Tidak Valid", metadata)
}
func SendErrorCode(c echo.Context, status int, code, msg string, metadata any) error {
	if msg == "" {
		msg = http.StatusText(status)
	}
	return c.JSON(status, Response[any]{ResponseCode: code, ResponseMessage: msg, Metadata: metadata})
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
