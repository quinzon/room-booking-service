package dto

import (
	"time"

	"room-booking-service/internal/domain"
)

type CreateRoomRequest struct {
	Name        string  `json:"name" validate:"required"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

type CreateRoomResponse struct {
	Room RoomResponse `json:"room"`
}

type ListRoomsResponse struct {
	Rooms []RoomResponse `json:"rooms"`
}

type RoomResponse struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	Capacity    *int       `json:"capacity"`
	CreatedAt   *time.Time `json:"createdAt"`
}

func NewCreateRoomResponse(room domain.Room) CreateRoomResponse {
	return CreateRoomResponse{
		Room: NewRoomResponse(room),
	}
}

func NewListRoomsResponse(rooms []domain.Room) ListRoomsResponse {
	responseRooms := make([]RoomResponse, 0, len(rooms))
	for _, room := range rooms {
		responseRooms = append(responseRooms, NewRoomResponse(room))
	}

	return ListRoomsResponse{
		Rooms: responseRooms,
	}
}

func NewRoomResponse(room domain.Room) RoomResponse {
	return RoomResponse{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   room.CreatedAt,
	}
}
