package redis

import (
	"context"
	"errors"
	"fmt"

	"github.com/ffokildam/ictis-schedule/internal/models"
	"github.com/mailru/easyjson"
	"github.com/redis/rueidis"
)

var ErrCacheMiss = errors.New("redis: key not found")

func (rc *Redis) GetWeeklyGroup(ctx context.Context, week int, groupUID string, schedule *models.Schedule) error {
	key := fmt.Sprintf("%d:%s", week, groupUID)

	data, err := rc.client.Do(ctx, rc.client.B().Get().Key(key).Build()).AsBytes()
	if err != nil {
		if errors.Is(err, rueidis.Nil) {
			return ErrCacheMiss
		}
		return fmt.Errorf("redis: %w", err)
	}

	err = easyjson.Unmarshal(data, schedule)
	if err != nil {
		return fmt.Errorf("redis error unmarshaling rec: %w", err)
	}

	return nil
}
