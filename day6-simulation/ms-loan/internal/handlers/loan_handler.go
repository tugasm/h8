package handlers

import (
	"ms-loan/internal/models"
	"ms-loan/internal/models/dto"
	"ms-loan/utils"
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
	key := c.Request().Header.Get(headerIdempotencyKey)
	if key == "" {
		return utils.SendErrorCode(c, http.StatusBadRequest, utils.RespCode(http.StatusBadRequest, "01"), "header Idempotency-Key wajib diisi", nil)
	}

	var reqPayload dto.CreateLoanRequest
	if err := c.Bind(&reqPayload); err != nil {
		return utils.RespondBadRequest(c, err)
	}

	if err := c.Validate(&reqPayload); err != nil {
		return utils.RespondBadRequest(c, err)
	}
	result, err := h.usecase.Create(c.Request().Context(), key, reqPayload)
	if err != nil {
		return utils.RespondError(c, err)
	}

	return utils.RespondOK(c, http.StatusCreated, result)
}
