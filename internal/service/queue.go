package service

import (
	"encoding/json"

	"github.com/hibiken/asynq"
	"github.com/emisell/emisell-snapshot/internal/config"
)

const TaskScreenshot = "screenshot:capture"

type QueueService struct {
	client *asynq.Client
}

type ScreenshotPayload struct {
	JobID     string `json:"job_id"`
	UserID    string `json:"user_id"`
	URL       string `json:"url"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Format    string `json:"format"`
	FullPage  bool   `json:"full_page"`
	Device    string `json:"device"`
	WaitUntil string `json:"wait_until"`
	WaitFor   string `json:"wait_for"`
	DelayMs   int    `json:"delay_ms"`
	DPR       int    `json:"dpr"`
	Quality   int    `json:"quality"`
}

func NewQueueService(cfg *config.Config) *QueueService {
	client := asynq.NewClient(asynq.RedisClientOpt{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
	})
	return &QueueService{client: client}
}

func (q *QueueService) Enqueue(payload ScreenshotPayload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	task := asynq.NewTask(TaskScreenshot, data)
	_, err = q.client.Enqueue(task, asynq.MaxRetry(3))
	return err
}

func (q *QueueService) Close() {
	q.client.Close()
}
