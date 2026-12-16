package error

import (
	"errors"
	"fmt"
	"ms-loan/internal/models"
	"net/http"
)

type errMapping struct {
	err      error
	httpCode int
	caseCode string
}

var errorMap = []errMapping{
	{models.ErrPolicyNotFound, http.StatusUnprocessableEntity, "01"},
	{models.ErrPolicyServiceUnavailable, http.StatusBadGateway, "02"},
	{models.ErrLoanNotFound, http.StatusNotFound, "03"},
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
