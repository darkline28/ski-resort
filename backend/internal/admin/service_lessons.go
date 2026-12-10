package admin

import (
	"context"
)

// LESSON BOOKINGS

func (s *Service) GetLessonBookings(ctx context.Context, filter LessonBookingFilter) ([]AdminLessonBooking, error) {
	if filter.Status != nil && !validLessonStatus(*filter.Status) {
		return nil, ErrInvalidInput
	}

	if filter.UserID != nil && *filter.UserID <= 0 {
		return nil, ErrInvalidInput
	}

	if filter.InstructorID != nil && *filter.InstructorID <= 0 {
		return nil, ErrInvalidInput
	}

	return s.repo.GetLessonBookings(ctx, filter)
}

func (s *Service) GetLessonBookingByID(ctx context.Context, id int) (*AdminLessonBooking, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	return s.repo.GetLessonBookingByID(ctx, id)
}

func (s *Service) UpdateLessonBookingStatus(ctx context.Context, id int, status string) (*AdminLessonBooking, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	switch status {
	case "cancelled", "completed", "no_show":
		return s.repo.UpdateLessonBookingStatus(ctx, id, status)
	default:
		return nil, ErrInvalidInput
	}
}

func (s *Service) UpdateOwnLessonBookingStatus(ctx context.Context, userID, bookingID int, status string) (*InstructorBooking, error) {
	if userID <= 0 || bookingID <= 0 {
		return nil, ErrInvalidInput
	}

	if status != "completed" && status != "no_show" {
		return nil, ErrInvalidInput
	}

	return s.repo.UpdateOwnLessonBookingStatus(ctx, userID, bookingID, status)
}
