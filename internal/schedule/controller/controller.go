package controller

import "github.com/ffokildam/ictis-schedule/internal/schedule/service"

type ScheduleController struct {
	Service service.ScheduleService
}

func NewScheduleController(service service.ScheduleService) *ScheduleController {
	return &ScheduleController{
		Service: service,
	}
}
