package handlers

import (
	"ms-day-4/internal/models"
	"ms-day-4/internal/models/dto"
	"ms-day-4/utils"
	"net/http"

	"github.com/labstack/echo/v4"
)

const headerIdempotencyKey = "Idempotency-Key"

type LoanHandler struct {
	usecase models.LoanUsecase
}

func NewLoanHandler(usecase models.LoanUsecase) *LoanHandler {
	return &LoanHandler{usecase: usecase}
}

func (h *LoanHandler) CreateLoan(c echo.Context) error {
	var reqPayload dto.CreateLoanRequest
	if err := c.Bind(&reqPayload); err != nil {
		return utils.RespondBadRequest(c, err)
	}

	if err := c.Validate(&reqPayload); err != nil {
		return utils.RespondBadRequest(c, err)
	}
	result, err := h.usecase.Create(c.Request().Context(), c.Request().Header.Get(headerIdempotencyKey), reqPayload)
	if err != nil {
		return utils.RespondError(c, err)
	}

	return utils.RespondOK(c, http.StatusOK, result)
}
