package stagingpireqpar

import (
	"database/sql"
	"math"
	"time"
)

func isExistingPIReqParRow(recnum sql.NullInt64) bool {
	return recnum.Valid && recnum.Int64 != 0
}

func sameDate(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func datesEqual(a, b *time.Time) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return sameDate(*a, *b)
}

func amountsEqual(a, b float64) bool {
	return math.Abs(a-b) < 0.00000001
}

func floatPtrEqual(a, b *float64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return amountsEqual(*a, *b)
}

func parcelaNeedsUpdate(stagingDt *time.Time, stagingValor *float64, erpDt *time.Time, erpValor *float64) bool {
	if !datesEqual(stagingDt, erpDt) {
		return true
	}
	return !floatPtrEqual(stagingValor, erpValor)
}
