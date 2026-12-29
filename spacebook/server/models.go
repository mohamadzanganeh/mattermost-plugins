package main

type Room struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Location string   `json:"location"`
	Capacity int      `json:"capacity"`
	Features []string `json:"features"`
	Active   bool     `json:"active"`
}
type Settings struct {
	DisplayName string   `json:"displayName"`
	Rooms       []Room   `json:"rooms"`
	Managers    []string `json:"managers"`
	OpenHour    int      `json:"openHour"`
	CloseHour   int      `json:"closeHour"`
	StepMinutes int      `json:"stepMinutes"`
}
type Booking struct {
	ID           string `json:"id"`
	RoomID       string `json:"roomId"`
	UserID       string `json:"userId"`
	Username     string `json:"username"`
	TeamName     string `json:"teamName,omitempty"`
	UserName     string `json:"userName"`
	Title        string `json:"title"`
	Description  string `json:"description,omitempty"`
	Start        string `json:"start"`
	End          string `json:"end"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
	Status       string `json:"status"`
	CancelledBy  string `json:"cancelledBy,omitempty"`
	CancelReason string `json:"cancelReason,omitempty"`
}
type createRequest struct {
	RoomID      string `json:"roomId"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Start       string `json:"start"`
	End         string `json:"end"`
}
type cancelRequest struct {
	Reason string `json:"reason"`
	RoomID string `json:"roomId"`
	Day    string `json:"day"`
}

func defaultSettings() Settings {
	return Settings{DisplayName: "SpaceBook", Rooms: []Room{{ID: "meeting-room", Name: "اتاق جلسه", Features: []string{}, Active: true}, {ID: "studio", Name: "استودیو", Features: []string{}, Active: true}}, OpenHour: 9, CloseHour: 18, StepMinutes: 60}
}
