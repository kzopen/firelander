package db

import "time"

// UnixSeconds returns a non-negative Unix-second timestamp; zero time and
// pre-epoch values use the schema's unset value, 0.
func UnixSeconds(value time.Time) uint64 {
	if value.IsZero() || value.Unix() < 0 {
		return 0
	}
	return uint64(value.Unix())
}
