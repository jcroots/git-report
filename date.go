package main

import (
	"fmt"
	"time"
)

// parseDate parses a date string as either RFC 3339 or YYYY-MM-DD.
// For YYYY-MM-DD, isSince controls whether midnight start or end is used:
//   - isSince=true  → 00:00:00 UTC (start of day)
//   - isSince=false → 23:59:59 UTC (end of day)
func parseDate(s string, isSince bool) (time.Time, error) {
	// Try RFC 3339 first.
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC(), nil
	}

	// Try date-only YYYY-MM-DD.
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("cannot parse date %q: expected RFC 3339 or YYYY-MM-DD format", s)
	}

	if isSince {
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), nil
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.UTC), nil
}
