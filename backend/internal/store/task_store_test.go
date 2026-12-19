package store

import (
	"database/sql"
	"testing"
	"time"
)

func TestNextDueDate(t *testing.T) {
	now := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name          string
		current       sql.NullString
		recurrence    string
		recurrenceDay sql.NullInt64
		want          string
	}{
		{
			name:       "daily from future due date",
			current:    sql.NullString{String: "2026-02-02", Valid: true},
			recurrence: "daily",
			want:       "2026-02-03",
		},
		{
			name:       "weekly overdue uses today",
			current:    sql.NullString{String: "2026-01-20", Valid: true},
			recurrence: "weekly",
			want:       "2026-02-07",
		},
		{
			name:          "monthly clamps short month",
			current:       sql.NullString{String: "2026-01-31", Valid: true},
			recurrence:    "monthly",
			recurrenceDay: sql.NullInt64{Int64: 31, Valid: true},
			want:          "2026-02-28",
		},
		{
			name:          "monthly keeps the anchor day after a short month",
			current:       sql.NullString{String: "2026-02-28", Valid: true},
			recurrence:    "monthly",
			recurrenceDay: sql.NullInt64{Int64: 31, Valid: true},
			want:          "2026-03-31",
		},
		{
			name:       "missing due date starts today",
			recurrence: "daily",
			want:       "2026-02-01",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got, _ := nextDueDate(tc.current, tc.recurrence, tc.recurrenceDay, now); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestNextDueDateSetsAnchorForUndatedMonthlyTask(t *testing.T) {
	next, anchor := nextDueDate(sql.NullString{}, "monthly", sql.NullInt64{}, time.Date(2030, 1, 31, 0, 0, 0, 0, time.UTC))
	if next != "2030-02-28" || !anchor.Valid || anchor.Int64 != 31 {
		t.Fatalf("got next=%s anchor=%v, want 2030-02-28 and 31", next, anchor)
	}
}
