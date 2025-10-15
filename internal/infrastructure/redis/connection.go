package redis

import (
	"context"
	"fmt"
	"github.com/ffokildam/ictis-schedule/internal/config"
	"github.com/ffokildam/ictis-schedule/internal/infrastructure/log"
	"github.com/ffokildam/ictis-schedule/internal/repository/redis"
	"time"

	"github.com/redis/rueidis"
	"go.uber.org/zap"
)

func NewRedisClient(ctx context.Context, conf config.RedisConfig) (*redis.Redis, error) {
	l := log.FromContext(ctx)

	cl, err := rueidis.NewClient(rueidis.ClientOption{
		InitAddress: []string{conf.Host},
		Password:    conf.Password,
	})
	if err == nil {
		l.Infof("connected to redis on host: %v ", conf.Host)
		redisCache := redis.NewRedis(cl)
		l.Infof("connected to redis on host: %v ", conf.Host)
		return redisCache, nil
	}
	l.Error("failed to connect to redis, trying 5 seconds to reconnect", zap.Error(err))
	ticker := time.NewTicker(1 * time.Second)
	ctxStop, cancel := context.WithTimeout(ctx, conf.ConnDeadline)
	defer cancel()

	for {
		select {
		case <-ctxStop.Done():
			return nil, fmt.Errorf("failed to connect to redis redis after %s", conf.ConnDeadline.String())

		case <-ticker.C:
			cl, err = rueidis.NewClient(rueidis.ClientOption{
				InitAddress: []string{conf.Host},
				Password:    conf.Password,
			})

			if err == nil {
				redisCache := redis.NewRedis(cl)
				l.Infof("connected to redis on host: %v ", conf.Host)
				return redisCache, nil
			}

			l.Errorf("failed to connect to redis, reconnecting...: %v", err)
		}
	}

}
