package selfcheck

import "time"

// parseTime parses an RFC3339 timestamp (test helper).
func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t.UTC()
}

// addSeconds returns an RFC3339 string advanced by n seconds.
func addSeconds(iso string, n float64) string {
	t, _ := time.Parse(time.RFC3339, iso)
	return t.Add(time.Duration(n * float64(time.Second))).UTC().Format(time.RFC3339)
}
