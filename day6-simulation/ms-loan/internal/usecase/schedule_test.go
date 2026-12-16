package usecase_test

import (
	"ms-loan/internal/usecase"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildSchedule(t *testing.T) {
	start := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		principal int64
		tenor     int
		wantFirst int64
		wantLast  int64
	}{
		{name: "habis dibagi", principal: 3_000_000, tenor: 3, wantFirst: 1_000_000, wantLast: 1_000_000},
		{name: "sisa diserap angsuran terakhir", principal: 5_000_000, tenor: 12, wantFirst: 416_666, wantLast: 416_674},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := usecase.BuildSchedule(tt.principal, tt.tenor, start)

			require.Len(t, got, tt.tenor)
			assert.Equal(t, tt.wantFirst, got[0].Principal)
			assert.Equal(t, tt.wantLast, got[tt.tenor-1].Principal)

			var total int64
			for _, in := range got {
				total += in.Principal
			}
			assert.Equal(t, tt.principal, total, "total pokok angsuran harus = pokok pinjaman")
			assert.Equal(t, start.AddDate(0, 1, 0), got[0].DueDate)
		})
	}
}
