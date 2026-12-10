package admin

import (
	"context"
)

// INSTRUCTOR SCHEDULES

func (s *Service) GetInstructorSchedules(ctx context.Context, instructorID int, filter ScheduleFilter) ([]InstructorSchedule, error) {
	if instructorID <= 0 {
		return nil, ErrInvalidInput
	}

	if filter.DateFrom != nil && filter.DateTo != nil && filter.DateFrom.After(*filter.DateTo) {
		return nil, ErrInvalidInput
	}

	return s.repo.GetInstructorSchedules(ctx, instructorID, filter)
}

func (s *Service) CreateInstructorSchedule(ctx context.Context, instructorID int, params CreateScheduleParams) (*InstructorSchedule, error) {
	if instructorID <= 0 {
		return nil, ErrInvalidInput
	}

	if params.StartsAt.IsZero() || params.EndsAt.IsZero() {
		return nil, ErrInvalidInput
	}

	if !params.StartsAt.Before(params.EndsAt) {
		return nil, ErrInvalidInput
	}

	return s.repo.CreateInstructorSchedule(ctx, instructorID, params)
}

func (s *Service) UpdateInstructorSchedule(ctx context.Context, instructorID, scheduleID int, params UpdateScheduleParams) (*InstructorSchedule, error) {
	if instructorID <= 0 || scheduleID <= 0 {
		return nil, ErrInvalidInput
	}

	if params.StartsAt == nil && params.EndsAt == nil {
		return nil, ErrInvalidInput
	}

	if params.StartsAt != nil && params.StartsAt.IsZero() {
		return nil, ErrInvalidInput
	}

	if params.EndsAt != nil && params.EndsAt.IsZero() {
		return nil, ErrInvalidInput
	}

	if params.StartsAt != nil && params.EndsAt != nil && !params.StartsAt.Before(*params.EndsAt) {
		return nil, ErrInvalidInput
	}

	return s.repo.UpdateInstructorSchedule(ctx, instructorID, scheduleID, params)
}

func (s *Service) DeleteInstructorSchedule(ctx context.Context, instructorID, scheduleID int) error {
	if instructorID <= 0 || scheduleID <= 0 {
		return ErrInvalidInput
	}

	return s.repo.DeleteInstructorSchedule(ctx, instructorID, scheduleID)
}
