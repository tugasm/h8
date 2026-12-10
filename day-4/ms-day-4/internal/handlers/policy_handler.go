package handlers

import (
	"context"
	"fmt"
	"ms-day-4/internal/models"
	"ms-day-4/utils"
	"net/http"

	"github.com/labstack/echo/v4"
)

type PolicyUsecase interface {
	List(ctx context.Context) ([]models.Policy, error)
	Create(ctx context.Context, policy models.Policy) (models.Policy, error)
}
type PolicyHandler struct {
	uc PolicyUsecase
}

func NewPolicyHandler(uc PolicyUsecase) *PolicyHandler {
	return &PolicyHandler{uc}
}

func (h *PolicyHandler) GetAllPolicies(c echo.Context) error {
	res, err := h.uc.List(c.Request().Context())
	if err != nil {
		return utils.RespondError(c, err)
	}
	return utils.RespondOK(c, http.StatusOK, res)
}

// CreatePolicy godoc
// @Summary Buat Polis Baru
// @Description Menerima body request untuk membuat data polis baru
// @Tags Policies
// @Accept json
// @Produce json
// @Param request body models.Policy true "Data polis baru"
// @Success 201 {object} utils.Response[models.Policy]
// @Failure 400 {object} map[string]any
// @Router /api/v1/policies [post]
func (h *PolicyHandler) CreatePolicy(c echo.Context) error {
	var req models.Policy
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid body payload"})
	}

	if err := c.Validate(&req); err != nil {
		fmt.Println(err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "validation error"})
	}

	resp, err := h.uc.Create(c.Request().Context(), req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "error when create policy"})
	}

	return c.JSON(http.StatusOK, resp)
}
