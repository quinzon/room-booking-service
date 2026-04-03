package service

import (
	"context"
	"time"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"

	"github.com/google/uuid"
)

type RoomsRepository interface {
	Create(ctx context.Context, room domain.Room) (*domain.Room, error)
	List(ctx context.Context) ([]domain.Room, error)
}

type RoomsService struct {
	roomsRepository RoomsRepository
}

func NewRoomsService(roomsRepository RoomsRepository) *RoomsService {
	return &RoomsService{
		roomsRepository: roomsRepository,
	}
}

func (s *RoomsService) Create(
	ctx context.Context,
	authenticatedUser domain.AuthenticatedUser,
	name string,
	description *string,
	capacity *int,
) (*domain.Room, error) {
	if authenticatedUser.Role != domain.UserRoleAdmin {
		return nil, apperrors.ErrForbidden
	}

	createdAt := time.Now().UTC()

	room := domain.Room{
		ID:          uuid.NewString(),
		Name:        name,
		Description: description,
		Capacity:    capacity,
		CreatedAt:   &createdAt,
	}

	createdRoom, err := s.roomsRepository.Create(ctx, room)
	if err != nil {
		return nil, err
	}

	return createdRoom, nil
}

func (s *RoomsService) List(ctx context.Context) ([]domain.Room, error) {
	return s.roomsRepository.List(ctx)
}
