package utils

import "time"

// NowLocal returns the current time in the system's local timezone.
func NowLocal() time.Time {
	return time.Now().In(time.Local)
}

// ToLocalRFC3339 takes a timestamp string (expected RFC3339) and returns
// the same instant formatted in the system's local timezone using RFC3339.
// If parsing fails, it returns the original string unchanged.
func ToLocalRFC3339(ts string) string {
	if ts == "" {
		return ts
	}

	// Try standard RFC3339 first
	if t, err := time.Parse(time.RFC3339, ts); err == nil {
		return t.In(time.Local).Format(time.RFC3339)
	}

	// Some feeds might omit seconds; try a more lenient layout
	const alt = "2006-01-02T15:04:05Z07:00"
	if t, err := time.Parse(alt, ts); err == nil {
		return t.In(time.Local).Format(time.RFC3339)
	}

	return ts
}
