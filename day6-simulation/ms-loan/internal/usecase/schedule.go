package usecase

import (
	"ms-loan/internal/models"
	"time"
)

// BuildSchedule membagi pokok rata per bulan. Sisa pembulatan diserap angsuran terakhir,
// sehingga total pokok angsuran selalu sama dengan pokok pinjaman (invariant 1).
// Contoh: 5.000.000 / 12 → angsuran 1–11 = 416.666, angsuran 12 = 416.674.
func BuildSchedule(principal int64, tenorMonths int, start time.Time) []models.Installment {
	// TODO (sesi 6):
	// 1. base = principal / tenorMonths
	// 2. loop i = 1..tenorMonths, amount = base
	// 3. angsuran terakhir: amount = principal - base*(tenorMonths-1)
	// 4. DueDate = start.AddDate(0, i, 0)
	return nil
}
