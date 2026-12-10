package admin

import (
	"context"
	"strings"
)

// EQUIPMENT

func (s *Service) CreateEquipment(ctx context.Context, params CreateEquipmentParams) (*Equipment, error) {
	params.Name = strings.TrimSpace(params.Name)

	if params.CategoryID <= 0 || params.Name == "" || params.PricePerHour < 0 {
		return nil, ErrInvalidInput
	}

	categoryCode, err := s.repo.GetEquipmentCategoryCode(ctx, params.CategoryID)
	if err != nil {
		return nil, err
	}
	sportType, err := resolveEquipmentSportType(categoryCode, params.Name, params.SportType)
	if err != nil {
		return nil, err
	}
	params.SportType = &sportType
	return s.repo.CreateEquipment(ctx, params)
}

func (s *Service) UpdateEquipment(ctx context.Context, id int, params UpdateEquipmentParams) (*Equipment, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	if params.CategoryID == nil && params.Name == nil && params.Description == nil && params.ImageURL == nil && params.PricePerHour == nil && params.SportType == nil {
		return nil, ErrInvalidInput
	}

	if params.CategoryID != nil && *params.CategoryID <= 0 {
		return nil, ErrInvalidInput
	}

	if params.Name != nil {
		name := strings.TrimSpace(*params.Name)
		if name == "" {
			return nil, ErrInvalidInput
		}
		params.Name = &name
	}

	if params.PricePerHour != nil && *params.PricePerHour < 0 {
		return nil, ErrInvalidInput
	}

	current, err := s.repo.GetEquipmentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	categoryID, name := current.CategoryID, current.Name
	requestedSportType := params.SportType
	if params.CategoryID != nil {
		categoryID = *params.CategoryID
	}
	if params.Name != nil {
		name = *params.Name
	}
	if requestedSportType == nil && categoryID == current.CategoryID {
		requestedSportType = &current.SportType
	}
	categoryCode, err := s.repo.GetEquipmentCategoryCode(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	sportType, err := resolveEquipmentSportType(categoryCode, name, requestedSportType)
	if err != nil {
		return nil, err
	}
	params.SportType = &sportType
	return s.repo.UpdateEquipment(ctx, id, params)
}

func (s *Service) DeleteEquipment(ctx context.Context, id int) error {
	if id <= 0 {
		return ErrInvalidInput
	}

	return s.repo.DeleteEquipment(ctx, id)
}
