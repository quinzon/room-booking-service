package service

import (
	"context"
	"time"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"

	"github.com/google/uuid"
)

type BookingSlotsRepository interface {
	GetByIDForUpdate(ctx context.Context, slotID string) (*domain.Slot, error)
}

type ConferenceLinkProvider interface {
	GetOrCreate(ctx context.Context, slotID string) (string, error)
}

type BookingsRepository interface {
	HasActiveBySlotID(ctx context.Context, slotID string) (bool, error)
	Create(ctx context.Context, booking domain.Booking) (*domain.Booking, error)
	GetByID(ctx context.Context, bookingID string) (*domain.Booking, error)
	ListFutureByUserID(ctx context.Context, userID string, now time.Time) ([]domain.Booking, error)
	CountAll(ctx context.Context) (int, error)
	ListPage(ctx context.Context, limit int, offset int) ([]domain.Booking, error)
	Cancel(ctx context.Context, bookingID string) (*domain.Booking, error)
}

type BookingsService struct {
	slotsRepository    BookingSlotsRepository
	bookingsRepository BookingsRepository
	conferenceLinks    ConferenceLinkProvider
	txManager          TransactionManager
}

func NewBookingsService(
	slotsRepository BookingSlotsRepository,
	bookingsRepository BookingsRepository,
	conferenceLinks ConferenceLinkProvider,
	txManager TransactionManager,
) *BookingsService {
	return &BookingsService{
		slotsRepository:    slotsRepository,
		bookingsRepository: bookingsRepository,
		conferenceLinks:    conferenceLinks,
		txManager:          txManager,
	}
}

func (s *BookingsService) Create(
	ctx context.Context,
	authenticatedUser domain.AuthenticatedUser,
	slotID string,
	createConferenceLink bool,
) (*domain.Booking, error) {
	if authenticatedUser.Role != domain.UserRoleUser {
		return nil, apperrors.ErrForbidden
	}

	now := time.Now().UTC()
	var createdBooking *domain.Booking

	err := s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		slot, err := s.slotsRepository.GetByIDForUpdate(txCtx, slotID)
		if err != nil {
			return err
		}

		if slot.Start.Before(now) {
			return apperrors.ErrInvalidRequest
		}

		hasActiveBooking, err := s.bookingsRepository.HasActiveBySlotID(txCtx, slot.ID)
		if err != nil {
			return err
		}

		if hasActiveBooking {
			return apperrors.ErrSlotAlreadyBooked
		}

		var conferenceLink *string
		if createConferenceLink {
			link, err := s.conferenceLinks.GetOrCreate(txCtx, slot.ID)
			if err != nil {
				return apperrors.ErrConferenceUnavailable
			}

			conferenceLink = &link
		}

		booking := domain.Booking{
			ID:             uuid.NewString(),
			SlotID:         slot.ID,
			UserID:         authenticatedUser.UserID,
			Status:         domain.BookingStatusActive,
			ConferenceLink: conferenceLink,
			CreatedAt:      new(now),
		}

		createdBooking, err = s.bookingsRepository.Create(txCtx, booking)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return createdBooking, nil
}

func (s *BookingsService) My(
	ctx context.Context,
	authenticatedUser domain.AuthenticatedUser,
) ([]domain.Booking, error) {
	if authenticatedUser.Role != domain.UserRoleUser {
		return nil, apperrors.ErrForbidden
	}

	return s.bookingsRepository.ListFutureByUserID(ctx, authenticatedUser.UserID, time.Now().UTC())
}

func (s *BookingsService) Cancel(
	ctx context.Context,
	authenticatedUser domain.AuthenticatedUser,
	bookingID string,
) (*domain.Booking, error) {
	if authenticatedUser.Role != domain.UserRoleUser {
		return nil, apperrors.ErrForbidden
	}

	booking, err := s.bookingsRepository.GetByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}

	if booking == nil {
		return nil, apperrors.ErrBookingNotFound
	}

	if booking.UserID != authenticatedUser.UserID {
		return nil, apperrors.ErrCancelAnotherUsers
	}

	cancelledBooking, err := s.bookingsRepository.Cancel(ctx, bookingID)
	if err != nil {
		return nil, err
	}

	if cancelledBooking == nil {
		return nil, apperrors.ErrBookingNotFound
	}

	return cancelledBooking, nil
}

func (s *BookingsService) List(
	ctx context.Context,
	authenticatedUser domain.AuthenticatedUser,
	page int,
	pageSize int,
) ([]domain.Booking, int, error) {
	if authenticatedUser.Role != domain.UserRoleAdmin {
		return nil, 0, apperrors.ErrForbidden
	}

	total, err := s.bookingsRepository.CountAll(ctx)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	bookings, err := s.bookingsRepository.ListPage(ctx, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}

	return bookings, total, nil
}
