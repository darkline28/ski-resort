package rental

import (
	"context"
	"errors"
	"testing"
	"time"
)

type ownershipRepo struct {
	RentalRepository
	booking   EquipmentRental
	cancelled bool
}

func (r *ownershipRepo) GetEquipmentBookingByID(context.Context, int) (EquipmentRental, error) {
	return r.booking, nil
}
func (r *ownershipRepo) CancelEquipmentBooking(context.Context, int, int) (EquipmentRental, error) {
	r.cancelled = true
	return r.booking, nil
}

func TestRentalOwnershipAndCancellation(t *testing.T) {
	ctx := context.Background()
	repo := &ownershipRepo{booking: EquipmentRental{ID: 1, UserID: 10, Status: "confirmed", StartsAt: time.Now().Add(time.Hour)}}
	svc := NewService(repo)
	if _, err := svc.GetEquipmentBookingByID(ctx, 11, 1); !errors.Is(err, ErrRentalForbidden) {
		t.Fatalf("foreign read: %v", err)
	}
	if _, err := svc.CancelEquipmentBooking(ctx, 11, 1); !errors.Is(err, ErrRentalForbidden) {
		t.Fatalf("foreign cancel: %v", err)
	}
	if repo.cancelled {
		t.Fatal("foreign booking cancelled")
	}
	repo.booking.Status = "issued"
	if _, err := svc.CancelEquipmentBooking(ctx, 10, 1); !errors.Is(err, ErrRentalCannotCancel) {
		t.Fatalf("issued cancel: %v", err)
	}
	repo.booking.Status = "confirmed"
	if _, err := svc.CancelEquipmentBooking(ctx, 10, 1); err != nil {
		t.Fatal(err)
	}
	if !repo.cancelled {
		t.Fatal("own booking not cancelled")
	}
}

func TestRentalPeriod(t *testing.T) {
	start := time.Now().Add(2 * time.Hour)
	for _, tc := range []struct {
		name       string
		start, end time.Time
		valid      bool
	}{
		{"hour", start, start.Add(time.Hour), true},
		{"multiple hours", start, start.Add(3 * time.Hour), true},
		{"short", start, start.Add(30 * time.Minute), false},
		{"fractional", start, start.Add(90 * time.Minute), false},
		{"reverse", start, start.Add(-time.Hour), false},
		{"past", start.Add(-3 * time.Hour), start, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateRentalPeriod(tc.start, tc.end)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v err=%v", tc.valid, err)
			}
		})
	}
}
