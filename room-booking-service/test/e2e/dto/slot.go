//go:build e2e

package dto

type ListSlotsResponse struct {
	Slots []Slot `json:"slots"`
}

type Slot struct {
	ID     string `json:"id"`
	RoomID string `json:"roomId"`
	Start  string `json:"start"`
	End    string `json:"end"`
}
