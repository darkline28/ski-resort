package admin

import (
	"context"
	"strings"
)

// INSTRUCTORS

func (s *Service) GetInstructors(ctx context.Context) ([]Instructor, error) {
	return s.repo.GetInstructors(ctx)
}

func (s *Service) GetInstructor(ctx context.Context, id int) (*Instructor, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	return s.repo.GetInstructorByID(ctx, id)
}

func (s *Service) CreateInstructor(ctx context.Context, params CreateInstructorParams) (*Instructor, error) {
	params.Specialization = strings.TrimSpace(params.Specialization)

	if params.UserID <= 0 || params.Specialization == "" || params.ExperienceYears < 0 {
		return nil, ErrInvalidInput
	}

	return s.repo.CreateInstructor(ctx, params)
}

func (s *Service) UpdateInstructor(ctx context.Context, id int, params UpdateInstructorParams) (*Instructor, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	if params.Specialization == nil && params.Description == nil && params.ExperienceYears == nil && params.ImageURL == nil && params.IsActive == nil {
		return nil, ErrInvalidInput
	}

	if params.Specialization != nil {
		specialization := strings.TrimSpace(*params.Specialization)
		if specialization == "" {
			return nil, ErrInvalidInput
		}
		params.Specialization = &specialization
	}

	if params.ExperienceYears != nil && *params.ExperienceYears < 0 {
		return nil, ErrInvalidInput
	}

	return s.repo.UpdateInstructor(ctx, id, params)
}

func (s *Service) DeleteInstructor(ctx context.Context, id int) error {
	if id <= 0 {
		return ErrInvalidInput
	}

	return s.repo.DeleteInstructor(ctx, id)
}

// INSTRUCTOR SERVICES

func (s *Service) GetInstructorServices(ctx context.Context, instructorID int) ([]ServiceModel, error) {
	if instructorID <= 0 {
		return nil, ErrInvalidInput
	}

	return s.repo.GetInstructorServices(ctx, instructorID)
}

func (s *Service) AssignInstructorService(ctx context.Context, instructorID, serviceID int) error {
	if instructorID <= 0 || serviceID <= 0 {
		return ErrInvalidInput
	}

	return s.repo.AssignInstructorService(ctx, instructorID, serviceID)
}

func (s *Service) RemoveInstructorService(ctx context.Context, instructorID, serviceID int) error {
	if instructorID <= 0 || serviceID <= 0 {
		return ErrInvalidInput
	}

	return s.repo.RemoveInstructorService(ctx, instructorID, serviceID)
}
