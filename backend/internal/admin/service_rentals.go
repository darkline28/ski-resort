package admin

import (
	"context"
)

// EQUIPMENT BOOKINGS

func (s *Service) GetEquipmentBookings(ctx context.Context, filter EquipmentBookingFilter) ([]AdminEquipmentRental, error) {
	if filter.Status != nil && !validRentalStatus(*filter.Status) {
		return nil, ErrInvalidInput
	}

	if filter.UserID != nil && *filter.UserID <= 0 {
		return nil, ErrInvalidInput
	}

	return s.repo.GetEquipmentBookings(ctx, filter)
}

func (s *Service) GetOverdueRentals(ctx context.Context) ([]AdminEquipmentRental, error) {
	return s.GetEquipmentBookings(ctx, EquipmentBookingFilter{OverdueOnly: true})
}

func (s *Service) GetRentalConflicts(ctx context.Context) ([]RentalConflict, error) {
	return s.repo.GetRentalConflicts(ctx)
}

func (s *Service) GetEquipmentBookingByID(ctx context.Context, id int) (*AdminEquipmentRental, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	return s.repo.GetEquipmentBookingByID(ctx, id)
}

func (s *Service) UpdateEquipmentBookingStatus(ctx context.Context, actorID, id int, status string) (*AdminEquipmentRental, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	switch status {
	case "confirmed", "cancelled", "issued", "returned":
		return s.repo.UpdateEquipmentBookingStatus(ctx, actorID, id, status)
	default:
		return nil, ErrInvalidInput
	}
}
