package api

import (
	"encoding/json"
	"errors"
)

func (request *UpdateProfileRequest) UnmarshalJSON(data []byte) error {
	var fields map[string]*string
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}

	var profile UpdateProfileRequest
	for field, value := range fields {
		if value == nil {
			return errors.New("profile fields must not be null")
		}
		switch field {
		case "name":
			profile.Name = value
		case "email":
			profile.Email = value
		case "phone":
			profile.Phone = value
		default:
			return errors.New("only name, email and phone can be updated")
		}
	}
	*request = profile
	return nil
}
