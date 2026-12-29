package stagingpireqpar

import (
	"database/sql"
	"testing"
	"time"
)

func TestIsExistingPIReqParRow(t *testing.T) {
	t.Parallel()

	if isExistingPIReqParRow(sql.NullInt64{}) {
		t.Fatal("null recnum should not be existing")
	}
	if isExistingPIReqParRow(sql.NullInt64{Int64: 0, Valid: true}) {
		t.Fatal("zero recnum should not be existing")
	}
	if !isExistingPIReqParRow(sql.NullInt64{Int64: 42, Valid: true}) {
		t.Fatal("positive recnum should be existing")
	}
}

func TestParcelaNeedsUpdate(t *testing.T) {
	t.Parallel()

	d1 := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 1, 11, 0, 0, 0, 0, time.UTC)
	v1 := 100.0
	v2 := 200.0

	if parcelaNeedsUpdate(&d1, &v1, &d1, &v1) {
		t.Fatal("identical values should not need update")
	}
	if !parcelaNeedsUpdate(&d2, &v1, &d1, &v1) {
		t.Fatal("different date should need update")
	}
	if !parcelaNeedsUpdate(&d1, &v2, &d1, &v1) {
		t.Fatal("different valor should need update")
	}
}
