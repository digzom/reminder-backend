package domain

import "time"

type User struct {
	ID        string    `json:"id"`
	Locale    string    `json:"locale"`
	CreatedAt time.Time `json:"created_at"`
}

type Reminder struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	Notes     string    `json:"notes"`
	Type      string    `json:"type"`
	Category  string    `json:"category"`
	Status    string    `json:"status"`
	PlaceID   *string   `json:"place_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	RadiusM   int       `json:"radius_m"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Place struct {
	ID              string    `json:"id"`
	Provider        string    `json:"provider"`
	ProviderPlaceID string    `json:"provider_place_id"`
	Name            string    `json:"name"`
	Address         string    `json:"address"`
	Latitude        float64   `json:"latitude"`
	Longitude       float64   `json:"longitude"`
	Types           []string  `json:"types"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type ReminderEvent struct {
	ID          string    `json:"id"`
	ReminderID  string    `json:"reminder_id"`
	EventType   string    `json:"event_type"`
	TriggeredAt time.Time `json:"triggered_at"`
}
