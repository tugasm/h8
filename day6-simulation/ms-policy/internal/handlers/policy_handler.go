package handlers

import (
	"context"
	"ms-policy/internal/models"
	"ms-policy/internal/models/dto"
	"ms-policy/utils"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type PolicyUsecase interface {
	List(ctx context.Context) ([]models.Policy, error)
	Get(ctx context.Context, id int64) (models.Policy, error)
	GetByPolicyNo(ctx context.Context, policyNo string) (models.Policy, error)
	Create(ctx context.Context, req dto.CreatePolicyRequest) (models.Policy, error)
	Update(ctx context.Context, id int64, req dto.UpdatePolicyRequest) (models.Policy, error)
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

// GetPolicy godoc
// @Summary Detail Polis
// @Tags Policies
// @Produce json
// @Param id path int true "ID polis"
// @Success 200 {object} utils.Response[models.Policy]
// @Failure 404 {object} utils.Response[any]
// @Router /api/v1/policies/{id} [get]
func (h *PolicyHandler) GetPolicy(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return utils.RespondBadRequest(c, err)
	}
	res, err := h.uc.Get(c.Request().Context(), id)
	if err != nil {
		return utils.RespondError(c, err)
	}
	return utils.RespondOK(c, http.StatusOK, res)
}

// GetPolicyByNo godoc
// @Summary Detail Polis berdasarkan nomor polis
// @Description Dipakai ms-loan untuk validasi polis saat pengajuan pinjaman
// @Tags Policies
// @Produce json
// @Param policyNo path string true "Nomor polis"
// @Success 200 {object} utils.Response[models.Policy]
// @Failure 404 {object} utils.Response[any]
// @Router /api/v1/policies/by-number/{policyNo} [get]
func (h *PolicyHandler) GetPolicyByNo(c echo.Context) error {
	res, err := h.uc.GetByPolicyNo(c.Request().Context(), c.Param("policyNo"))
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
// @Param request body dto.CreatePolicyRequest true "Data polis baru"
// @Success 201 {object} utils.Response[models.Policy]
// @Failure 400 {object} utils.Response[any]
// @Failure 409 {object} utils.Response[any]
// @Router /api/v1/policies [post]
func (h *PolicyHandler) CreatePolicy(c echo.Context) error {
	var req dto.CreatePolicyRequest
	if err := c.Bind(&req); err != nil {
		return utils.RespondBadRequest(c, err)
	}
	if err := c.Validate(&req); err != nil {
		return utils.RespondBadRequest(c, err)
	}
	res, err := h.uc.Create(c.Request().Context(), req)
	if err != nil {
		return utils.RespondError(c, err)
	}
	return utils.RespondOK(c, http.StatusCreated, res)
}

// UpdatePolicy godoc
// @Summary Ubah Polis
// @Tags Policies
// @Accept json
// @Produce json
// @Param id path int true "ID polis"
// @Param request body dto.UpdatePolicyRequest true "Data polis"
// @Success 200 {object} utils.Response[models.Policy]
// @Failure 400 {object} utils.Response[any]
// @Failure 404 {object} utils.Response[any]
// @Router /api/v1/policies/{id} [put]
func (h *PolicyHandler) UpdatePolicy(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return utils.RespondBadRequest(c, err)
	}
	var req dto.UpdatePolicyRequest
	if err := c.Bind(&req); err != nil {
		return utils.RespondBadRequest(c, err)
	}
	if err := c.Validate(&req); err != nil {
		return utils.RespondBadRequest(c, err)
	}
	res, err := h.uc.Update(c.Request().Context(), id, req)
	if err != nil {
		return utils.RespondError(c, err)
	}
	return utils.RespondOK(c, http.StatusOK, res)
}

func parseID(c echo.Context) (int64, error) {
	return strconv.ParseInt(c.Param("id"), 10, 64)
}
