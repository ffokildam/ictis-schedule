package service

import (
	"github.com/ffokildam/ictis-schedule/internal/adapters/schedule"
	"github.com/ffokildam/ictis-schedule/internal/repository/redis"
)

type ScheduleService struct {
	cache redis.Redis
	api   schedule.ScheduleAdapter
}

func NewScheduleService(cache redis.Redis, api schedule.ScheduleAdapter) *ScheduleService {
	return &ScheduleService{
		cache: cache,
		api:   api,
	}
}
