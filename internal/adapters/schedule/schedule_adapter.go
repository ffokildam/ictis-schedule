package schedule

import (
	"bytes"
	"context"
	"fmt"
	"github.com/ffokildam/ictis-schedule/internal/models"
	"github.com/mailru/easyjson"
	"io"
	"net/http"
	"time"
)

const (
	getSchedulePath = "/api/Schedule"
)

type ScheduleAdapter struct {
	baseURL    string
	httpClient *http.Client
}

func NewScheduleAdapter(baseURL string) *ScheduleAdapter {
	return &ScheduleAdapter{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: time.Second * 10},
	}
}

func (c *ScheduleAdapter) GetSchedule(ctx context.Context, start, end string, groupUID string) (*models.IctisAPI, error) {

	payload := models.ScheduleRequest{
		Size:    100,
		TimeMin: start,
		TimeMax: end,
		AttendeePersonID: []string{
			groupUID,
		},
	}

	bodyBytes, err := easyjson.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshalling schedule request error: %w", err)
	}

	url := c.baseURL + getSchedulePath

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status code %d", resp.StatusCode)
	}

	var schedule models.IctisAPI

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body error: %w", err)
	}

	if err := easyjson.Unmarshal(data, &schedule); err != nil {
		return nil, fmt.Errorf("easyjson decode schedule error: %w", err)
	}

	return &schedule, nil
}
