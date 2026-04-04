package dto

import "room-booking-service/internal/domain"

type CreateScheduleRequest struct {
	ID         string `json:"id" validate:"omitempty,uuid"`
	RoomID     string `json:"roomId" validate:"required,uuid"`
	DaysOfWeek []int  `json:"daysOfWeek" validate:"required,min=1,dive,min=1,max=7"`
	StartTime  string `json:"startTime" validate:"required"`
	EndTime    string `json:"endTime" validate:"required"`
}

type CreateScheduleResponse struct {
	Schedule ScheduleResponse `json:"schedule"`
}

type ScheduleResponse struct {
	ID         string `json:"id"`
	RoomID     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

func NewCreateScheduleResponse(schedule domain.Schedule) CreateScheduleResponse {
	return CreateScheduleResponse{
		Schedule: NewScheduleResponse(schedule),
	}
}

func NewScheduleResponse(schedule domain.Schedule) ScheduleResponse {
	return ScheduleResponse{
		ID:         schedule.ID,
		RoomID:     schedule.RoomID,
		DaysOfWeek: append([]int(nil), schedule.DaysOfWeek...),
		StartTime:  schedule.StartTime,
		EndTime:    schedule.EndTime,
	}
}
