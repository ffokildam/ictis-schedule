package redis

import (
	"github.com/redis/rueidis"
)

type Redis struct {
	client rueidis.Client
}

func NewRedis(cl rueidis.Client) *Redis {
	return &Redis{
		client: cl,
	}
}
