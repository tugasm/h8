package handlers

import (
	"ms-sentosa-loanapp/internal/models"
	"ms-sentosa-loanapp/internal/usecase"
	"net/http"

	"github.com/labstack/echo/v4"
)

type PolicyHandler struct {
	uc *usecase.PolicyUsecase
}

func NewPolicyHandler() *PolicyHandler {
	return &PolicyHandler{uc: usecase.NewPolicyUsecase()}
}

func (h *PolicyHandler) GetAllPolicies(c echo.Context) error {
	return c.JSON(http.StatusOK, h.uc.List(c.Request().Context()))
}

func (h *PolicyHandler) CreatePolicy(c echo.Context) error {
	var req models.Policy
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid body payload"})
	}
	resp, err := h.uc.Create(c.Request().Context(), req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "error when create policy"})
	}

	return c.JSON(http.StatusOK, resp)
}
