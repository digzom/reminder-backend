package validation

import "testing"

func TestValidateReminder(t *testing.T) {
	tests := []struct {
		name         string
		title        string
		reminderType string
		category     string
		lat          float64
		lng          float64
		radius       int
		wantErr      bool
	}{
		{"missing title", "", TypePlace, "", 1, 1, 100, true},
		{"invalid type", "Buy milk", "other", "", 1, 1, 100, true},
		{"category missing", "Buy milk", TypeCategory, "", 1, 1, 100, true},
		{"place invalid radius", "Buy milk", TypePlace, "", 1, 1, 0, true},
		{"place invalid lat", "Buy milk", TypePlace, "", 120, 1, 100, true},
		{"place ok", "Buy milk", TypePlace, "", -10, 20, 100, false},
		{"category ok", "Buy milk", TypeCategory, "supermarket", 0, 0, 0, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateReminder(test.title, test.reminderType, test.category, test.lat, test.lng, test.radius)
			if test.wantErr && err == nil {
				t.Fatalf("expected error")
			}
			if !test.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestValidateStatus(t *testing.T) {
	if err := ValidateStatus(StatusActive); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := ValidateStatus("bad"); err == nil {
		t.Fatalf("expected error")
	}
}
