package redis

import (
	"context"
	"fmt"
	"github.com/ffokildam/ictis-schedule/internal/models"
	"github.com/mailru/easyjson"
	"github.com/redis/rueidis"
	"time"
)

func (rc *Redis) InsertWeeklyGroup(ctx context.Context, week int, groupUID string, schedule models.Schedule, exp time.Duration) error {
	data, err := easyjson.Marshal(schedule)
	if err != nil {
		return fmt.Errorf("redis error: %w", err)
	}

	key := fmt.Sprintf("%d:%s", week, groupUID)

	err = rc.client.Do(ctx, rc.client.B().Set().Key(key).Value(rueidis.BinaryString(data)).Ex(exp).Build()).Error()
	if err != nil {
		return fmt.Errorf("redis error: %w", err)
	}
	return nil

}
