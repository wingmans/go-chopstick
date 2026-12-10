package sqlite

import "time"

// TimestampLayout stores UTC instants as sortable text. SQLite's
// CURRENT_TIMESTAMP uses the same layout at whole-second precision.
const TimestampLayout = time.DateTime + ".999999999"

// ParseTimestamp reads UTC text and the RFC3339 timestamps already on disk.
func ParseTimestamp(value string) (time.Time, error) {
	parsed, err := time.Parse(TimestampLayout, value)
	if err == nil {
		return parsed, nil
	}

	return time.Parse(time.RFC3339Nano, value)
}
