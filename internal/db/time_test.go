package db

import (
	"testing"
	"time"
)

func TestUnixSeconds(t *testing.T) {
	tests := []struct {
		name string
		when time.Time
		want uint64
	}{
		{name: "zero time", when: time.Time{}, want: 0},
		{name: "unix second", when: time.Unix(1_700_000_123, 999_000_000), want: 1_700_000_123},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := UnixSeconds(tt.when); got != tt.want {
				t.Fatalf("UnixSeconds(%v) = %d, want %d", tt.when, got, tt.want)
			}
		})
	}
}
