package error

import (
	"errors"
	"fmt"
	"ms-policy/internal/models"
	"net/http"
)

type errMapping struct {
	err      error
	httpCode int
	caseCode string
}

var errorMap = []errMapping{
	{models.ErrInvalidPolicy, http.StatusBadRequest, "01"},
	{models.ErrPolicyNotFound, http.StatusNotFound, "02"},
	{models.ErrDuplicatePolicyNo, http.StatusConflict, "03"},
	{models.ErrDBTimeout, http.StatusGatewayTimeout, "04"},
}

func ResolveError(err error) (int, string, string) {
	for _, m := range errorMap {
		if errors.Is(err, m.err) {
			return m.httpCode, fmt.Sprintf("%d%s", m.httpCode, m.caseCode), m.err.Error()
		}
	}
	return http.StatusInternalServerError, fmt.Sprintf("%d%s", http.StatusInternalServerError, "00"), "terjadi kesalahan pada server"
}
