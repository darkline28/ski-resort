package admin

import (
	"context"
	"strings"
)

// CLIENTS

func (s *Service) GetClients(ctx context.Context) ([]Client, error) {
	return s.repo.GetClients(ctx)
}

// SERVICES

func (s *Service) GetServices(ctx context.Context) ([]ServiceModel, error) {
	return s.repo.GetServices(ctx)
}

func (s *Service) GetService(ctx context.Context, id int) (*ServiceModel, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	return s.repo.GetServiceByID(ctx, id)
}

func (s *Service) CreateService(ctx context.Context, params CreateServiceParams) (*ServiceModel, error) {
	params.Name = strings.TrimSpace(params.Name)

	if params.Name == "" || params.DurationMinutes <= 0 || params.Price < 0 {
		return nil, ErrInvalidInput
	}

	return s.repo.CreateService(ctx, params)
}

func (s *Service) UpdateService(ctx context.Context, id int, params UpdateServiceParams) (*ServiceModel, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	if params.Name == nil && params.Description == nil && params.DurationMinutes == nil && params.Price == nil && params.IsActive == nil {
		return nil, ErrInvalidInput
	}

	if params.Name != nil {
		name := strings.TrimSpace(*params.Name)
		if name == "" {
			return nil, ErrInvalidInput
		}
		params.Name = &name
	}

	if params.DurationMinutes != nil && *params.DurationMinutes <= 0 {
		return nil, ErrInvalidInput
	}

	if params.Price != nil && *params.Price < 0 {
		return nil, ErrInvalidInput
	}

	return s.repo.UpdateService(ctx, id, params)
}

func (s *Service) DeleteService(ctx context.Context, id int) error {
	if id <= 0 {
		return ErrInvalidInput
	}

	return s.repo.DeleteService(ctx, id)
}
