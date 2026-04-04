package dto

import "room-booking-service/internal/domain"

type ListSlotsResponse struct {
	Slots []SlotResponse `json:"slots"`
}

type SlotResponse struct {
	ID     string `json:"id"`
	RoomID string `json:"roomId"`
	Start  string `json:"start"`
	End    string `json:"end"`
}

func NewListSlotsResponse(slots []domain.Slot) ListSlotsResponse {
	responseSlots := make([]SlotResponse, 0, len(slots))
	for _, slot := range slots {
		responseSlots = append(responseSlots, NewSlotResponse(slot))
	}

	return ListSlotsResponse{
		Slots: responseSlots,
	}
}

func NewSlotResponse(slot domain.Slot) SlotResponse {
	return SlotResponse{
		ID:     slot.ID,
		RoomID: slot.RoomID,
		Start:  slot.Start.UTC().Format("2006-01-02T15:04:05Z"),
		End:    slot.End.UTC().Format("2006-01-02T15:04:05Z"),
	}
}
