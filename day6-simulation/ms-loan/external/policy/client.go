package policy

import (
	"context"
	"encoding/json"
	"fmt"
	"ms-loan/internal/models"
	"ms-loan/internal/shared"
	"net/http"
	"net/url"
	"time"

	"github.com/labstack/echo/v4"
)

const pathPolicyByNo = "/api/v1/policies/by-number/"

// policyResponse : bentuk envelope utils.Response milik ms-policy, hanya field yang dipakai.
type policyResponse struct {
	Data struct {
		PolicyNo   string `json:"policyNo"`
		HolderName string `json:"holderName"`
	} `json:"data"`
}

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{baseURL: baseURL, http: &http.Client{Timeout: timeout}}
}

func (c *Client) GetByPolicyNo(ctx context.Context, policyNo string) (models.Policy, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+pathPolicyByNo+url.PathEscape(policyNo), nil)
	if err != nil {
		return models.Policy{}, fmt.Errorf("policy client: build request: %w", err)
	}
	// request ID diteruskan agar log ms-loan dan ms-policy bisa ditelusuri bersama
	if rid := shared.GetRequestID(ctx); rid != "" {
		req.Header.Set(echo.HeaderXRequestID, rid)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return models.Policy{}, fmt.Errorf("policy client: %w: %w", models.ErrPolicyServiceUnavailable, err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return models.Policy{}, models.ErrPolicyNotFound
	case resp.StatusCode != http.StatusOK:
		return models.Policy{}, fmt.Errorf("policy client: status %d: %w", resp.StatusCode, models.ErrPolicyServiceUnavailable)
	}

	var body policyResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return models.Policy{}, fmt.Errorf("policy client: decode response: %w", err)
	}
	return models.Policy{PolicyNo: body.Data.PolicyNo, HolderName: body.Data.HolderName}, nil
}
