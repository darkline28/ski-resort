package admin

import "strings"

func resolveEquipmentSportType(categoryCode string, name string, requested *string) (string, error) {
	sportType := ""
	if requested != nil {
		sportType = strings.ToLower(strings.TrimSpace(*requested))
		if sportType == "" {
			return "", ErrInvalidInput
		}
	}
	switch categoryCode {
	case "ski", "snowboard":
		if sportType != "" && sportType != categoryCode {
			return "", ErrInvalidInput
		}
		return categoryCode, nil
	case "helmet", "jacket", "pants", "goggles":
		if sportType != "" && sportType != "universal" {
			return "", ErrInvalidInput
		}
		return "universal", nil
	case "boots":
		if sportType == "" {
			name = strings.ToLower(name)
			isSki := strings.Contains(name, "лыж")
			isSnowboard := strings.Contains(name, "сноуборд")
			switch {
			case isSki && !isSnowboard:
				sportType = "ski"
			case isSnowboard && !isSki:
				sportType = "snowboard"
			default:
				return "", ErrInvalidInput
			}
		}
		if sportType != "ski" && sportType != "snowboard" {
			return "", ErrInvalidInput
		}
		return sportType, nil
	default:
		return "", ErrInvalidInput
	}
}
