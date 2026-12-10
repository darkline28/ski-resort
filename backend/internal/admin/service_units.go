package admin

import (
	"context"
	"strings"
	"unicode/utf8"
)

// EQUIPMENT UNITS

func (s *Service) GetEquipmentUnits(ctx context.Context, equipmentID *int) ([]EquipmentUnit, error) {
	if equipmentID != nil && *equipmentID <= 0 {
		return nil, ErrInvalidInput
	}

	return s.repo.GetEquipmentUnits(ctx, equipmentID)
}

func (s *Service) CreateEquipmentUnit(ctx context.Context, params CreateEquipmentUnitParams) (*EquipmentUnit, error) {
	params.InventoryNumber = strings.TrimSpace(params.InventoryNumber)
	params.Size = strings.TrimSpace(params.Size)

	if params.EquipmentID <= 0 || params.InventoryNumber == "" || params.Size == "" {
		return nil, ErrInvalidInput
	}

	if !validUnitStatus(params.Status) {
		return nil, ErrInvalidInput
	}

	return s.repo.CreateEquipmentUnit(ctx, params)
}

func (s *Service) UpdateEquipmentUnit(ctx context.Context, id int, params UpdateEquipmentUnitParams) (*EquipmentUnit, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	if params.InventoryNumber == nil && params.Size == nil && params.Status == nil {
		return nil, ErrInvalidInput
	}

	if params.InventoryNumber != nil {
		number := strings.TrimSpace(*params.InventoryNumber)
		if number == "" {
			return nil, ErrInvalidInput
		}
		params.InventoryNumber = &number
	}

	if params.Size != nil {
		size := strings.TrimSpace(*params.Size)
		if size == "" {
			return nil, ErrInvalidInput
		}
		params.Size = &size
	}

	if params.Status != nil && !validUnitStatus(*params.Status) {
		return nil, ErrInvalidInput
	}

	if params.Reason != nil {
		reason := strings.TrimSpace(*params.Reason)
		if utf8.RuneCountInString(reason) > 500 || strings.ContainsRune(reason, 0) {
			return nil, ErrInvalidInput
		}
		params.Reason = &reason
	}
	return s.repo.UpdateEquipmentUnit(ctx, id, params)
}
