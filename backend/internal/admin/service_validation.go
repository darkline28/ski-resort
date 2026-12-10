package admin

// VALIDATION HELPERS

func validLessonStatus(status string) bool {
	switch status {
	case "confirmed", "cancelled", "completed", "no_show":
		return true
	default:
		return false
	}
}

func validRentalStatus(status string) bool {
	switch status {
	case "pending", "confirmed", "issued", "returned", "cancelled":
		return true
	default:
		return false
	}
}

func validUnitStatus(status string) bool {
	switch status {
	case "available", "maintenance", "written_off":
		return true
	default:
		return false
	}
}

func validSportType(sportType string) bool {
	return sportType == "ski" || sportType == "snowboard"
}

func validAgeGroup(ageGroup string) bool {
	return ageGroup == "adult" || ageGroup == "child"
}

func validSetItems(items []EquipmentSetItemParams) bool {
	if len(items) == 0 {
		return false
	}

	categories := make(map[int]bool, len(items))

	for _, item := range items {
		if item.CategoryID <= 0 || item.Quantity <= 0 {
			return false
		}

		if categories[item.CategoryID] {
			return false
		}

		categories[item.CategoryID] = true
	}

	return true
}
