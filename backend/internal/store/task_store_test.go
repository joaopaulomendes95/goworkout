package store

import (
	"database/sql"
	"testing"
	"time"
)

func TestNextDueDate(t *testing.T) {
	now := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name       string
		current    sql.NullString
		recurrence string
		want       string
	}{
		{"daily from future due date", sql.NullString{String: "2026-02-02", Valid: true}, "daily", "2026-02-03"},
		{"weekly overdue uses today", sql.NullString{String: "2026-01-20", Valid: true}, "weekly", "2026-02-07"},
		{"monthly clamps short month", sql.NullString{String: "2026-01-31", Valid: true}, "monthly", "2026-02-28"},
		{"missing due date starts today", sql.NullString{}, "daily", "2026-02-01"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := nextDueDate(tc.current, tc.recurrence, now); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}
