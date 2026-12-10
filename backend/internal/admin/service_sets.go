package admin

import (
	"context"
	"strings"
)

// EQUIPMENT SETS

func (s *Service) CreateEquipmentSet(ctx context.Context, params CreateEquipmentSetParams) (*EquipmentSet, error) {
	params.Name = strings.TrimSpace(params.Name)

	if params.Name == "" || params.PricePerHour < 0 {
		return nil, ErrInvalidInput
	}

	if !validSportType(params.SportType) || !validAgeGroup(params.AgeGroup) {
		return nil, ErrInvalidInput
	}

	if !validSetItems(params.Items) {
		return nil, ErrInvalidInput
	}

	return s.repo.CreateEquipmentSet(ctx, params)
}

func (s *Service) UpdateEquipmentSet(ctx context.Context, id int, params UpdateEquipmentSetParams) (*EquipmentSet, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	if params.Name == nil && params.Description == nil && params.SportType == nil && params.AgeGroup == nil && params.PricePerHour == nil && params.IsActive == nil && params.Items == nil {
		return nil, ErrInvalidInput
	}

	if params.Name != nil {
		name := strings.TrimSpace(*params.Name)
		if name == "" {
			return nil, ErrInvalidInput
		}
		params.Name = &name
	}

	if params.SportType != nil && !validSportType(*params.SportType) {
		return nil, ErrInvalidInput
	}

	if params.AgeGroup != nil && !validAgeGroup(*params.AgeGroup) {
		return nil, ErrInvalidInput
	}

	if params.PricePerHour != nil && *params.PricePerHour < 0 {
		return nil, ErrInvalidInput
	}

	if params.Items != nil && !validSetItems(*params.Items) {
		return nil, ErrInvalidInput
	}

	return s.repo.UpdateEquipmentSet(ctx, id, params)
}

func (s *Service) DeleteEquipmentSet(ctx context.Context, id int) error {
	if id <= 0 {
		return ErrInvalidInput
	}

	return s.repo.DeleteEquipmentSet(ctx, id)
}
