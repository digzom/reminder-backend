package validation

import "errors"

const (
	TypePlace    = "place"
	TypeCategory = "category"

	StatusActive  = "active"
	StatusDone    = "done"
	StatusSnoozed = "snoozed"
)

func ValidateReminder(title string, reminderType string, category string, lat float64, lng float64, radius int) error {
	if title == "" {
		return errors.New("title is required")
	}
	if reminderType != TypePlace && reminderType != TypeCategory {
		return errors.New("invalid reminder type")
	}
	if reminderType == TypeCategory && category == "" {
		return errors.New("category is required")
	}
	if reminderType == TypePlace {
		if radius <= 0 {
			return errors.New("radius_m must be positive")
		}
		if !validLatLng(lat, lng) {
			return errors.New("invalid latitude/longitude")
		}
	}
	return nil
}

func ValidateStatus(status string) error {
	switch status {
	case "", StatusActive, StatusDone, StatusSnoozed:
		return nil
	default:
		return errors.New("invalid status")
	}
}

func validLatLng(lat float64, lng float64) bool {
	if lat < -90 || lat > 90 {
		return false
	}
	if lng < -180 || lng > 180 {
		return false
	}
	return true
}
