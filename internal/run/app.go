package run

import (
	"context"
	"fmt"
	"os"

	"github.com/ffokildam/ictis-schedule/internal/adapters/schedule"
	"github.com/ffokildam/ictis-schedule/internal/config"
	"github.com/ffokildam/ictis-schedule/internal/infrastructure/log"
	"github.com/ffokildam/ictis-schedule/internal/infrastructure/redis"
	"github.com/ffokildam/ictis-schedule/internal/schedule/controller"
	"github.com/ffokildam/ictis-schedule/internal/schedule/service"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

var defaultLevel = zap.NewAtomicLevelAt(zap.InfoLevel)

// полная хуйня надо отдельный сервак по CA
func Run(ctx context.Context) error {
	cfg, err := config.New()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	l := log.New(defaultLevel, os.Stdout)
	ctx = log.WithLogger(ctx, l)

	cl := schedule.NewScheduleAdapter(cfg.API.BaseURL)

	redisCache, err := redis.NewRedisClient(ctx, cfg.Redis)
	if err != nil {
		return fmt.Errorf("init redis client: %w", err)
	}

	serv := service.NewScheduleService(*redisCache, *cl)

	conr := controller.NewScheduleController(*serv)

	app := fiber.New()

	app.Post("/schedule", conr.GetSchedule)

	if err := app.Listen(":8081"); err != nil {
		return fmt.Errorf("start fiber: %w", err)
	}

	return nil
}
