package admin

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRentalTransitionBoundaries(t *testing.T) {
	start := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	for _, tc := range []struct {
		name, current, next string
		now                 time.Time
		want                bool
	}{
		{"early issue", "confirmed", "issued", start.Add(-time.Nanosecond), false},
		{"issue at start", "confirmed", "issued", start, true},
		{"issue before end", "confirmed", "issued", end.Add(-time.Nanosecond), true},
		{"expired issue", "confirmed", "issued", end, false},
		{"late return", "issued", "returned", end.Add(24 * time.Hour), true},
		{"repeat return", "returned", "returned", end, false},
		{"cancel issued", "issued", "cancelled", start, false},
		{"cancel missed pickup", "confirmed", "cancelled", end, false},
		{"confirm expired", "pending", "confirmed", end, false},
		{"issue pending", "pending", "issued", start, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := validRentalTransition(tc.current, tc.next, start, end, tc.now); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestInvalidRentalReplacement(t *testing.T) {
	service := NewService(nil)
	for _, tc := range []struct {
		booking, old, next int
		reason             string
	}{
		{0, 1, 2, "reason"},
		{1, 1, 1, "reason"},
		{1, 1, 2, " "},
	} {
		if _, err := service.ReplaceRentalUnit(context.Background(), 1, tc.booking, tc.old, tc.next, tc.reason); !errors.Is(err, ErrInvalidInput) {
			t.Fatal(err)
		}
	}
}
