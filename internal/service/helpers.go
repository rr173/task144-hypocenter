package service

import (
	"database/sql"
	"time"
)

// sqlTx is *database/sql.Tx (a type alias so the InTx closures across the
// service package can name a concrete parameter type without importing
// database/sql at every call site).
type sqlTx = sql.Tx

// --- helpers used across service files ---

// epochOf parses an RFC3339 string to a unix epoch (seconds, float). Returns
// 0 on parse failure (callers validate upstream).
func epochOf(iso string) float64 {
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return 0
	}
	return float64(t.Unix())
}

// isoOf formats a unix epoch back to RFC3339 (UTC).
func isoOf(epoch float64) string {
	s := int64(epoch)
	ns := int64((epoch - float64(s)) * 1e9)
	return time.Unix(s, ns).UTC().Format(time.RFC3339)
}
