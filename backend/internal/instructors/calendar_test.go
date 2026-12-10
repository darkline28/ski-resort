package instructors

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestCalendarFree(t *testing.T) {
	start := time.Date(2026, 12, 11, 6, 0, 0, 0, time.UTC)
	at := func(hours int) time.Time { return start.Add(time.Duration(hours) * time.Hour) }
	schedules := []InstructorSchedule{{StartsAt: at(0), EndsAt: at(8)}}
	for _, tc := range []struct {
		name string
		busy []BookedInterval
		want []AvailableSlot
	}{
		{"empty", nil, []AvailableSlot{{StartsAt: at(0), EndsAt: at(8)}}},
		{"overlap and touching", []BookedInterval{{StartsAt: at(-1), EndsAt: at(1)}, {StartsAt: at(0), EndsAt: at(2)}, {StartsAt: at(2), EndsAt: at(3)}, {StartsAt: at(6), EndsAt: at(9)}}, []AvailableSlot{{StartsAt: at(3), EndsAt: at(6)}}},
		{"complete", []BookedInterval{{StartsAt: at(0), EndsAt: at(8)}}, []AvailableSlot{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := calendarFree(schedules, tc.busy); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestCalendarRange(t *testing.T) {
	from := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	begin, end, err := calendarRange(from, from)
	if err != nil || !begin.Equal(from.Add(-3*time.Hour)) || end.Sub(begin) != 24*time.Hour {
		t.Fatal(begin, end, err)
	}
	for _, to := range []time.Time{from.AddDate(0, 0, -1), from.AddDate(0, 0, 366)} {
		if _, _, err := calendarRange(from, to); !errors.Is(err, ErrInvalidCalendarRange) {
			t.Fatal(err)
		}
	}
}

func TestInvalidTimeOff(t *testing.T) {
	s := NewInstructorService(nil)
	now := time.Now()
	for _, block := range []TimeOff{
		{StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour)},
		{StartsAt: now.Add(2 * time.Hour), EndsAt: now.Add(time.Hour)},
	} {
		if _, err := s.SaveTimeOff(context.Background(), 1, 0, block); !errors.Is(err, ErrInvalidTimeOff) {
			t.Fatal(err)
		}
	}
}
