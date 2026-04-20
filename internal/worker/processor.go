package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/hibiken/asynq"
	"github.com/emisell/emisell-snapshot/internal/model"
	"github.com/emisell/emisell-snapshot/internal/repository"
	"github.com/emisell/emisell-snapshot/internal/service"
)

type Processor struct {
	pool           *BrowserPool
	storage        *service.StorageService
	screenshotRepo *repository.ScreenshotRepo
	userRepo       *repository.UserRepo
}

func NewProcessor(pool *BrowserPool, storage *service.StorageService, ssRepo *repository.ScreenshotRepo, userRepo *repository.UserRepo) *Processor {
	return &Processor{
		pool:           pool,
		storage:        storage,
		screenshotRepo: ssRepo,
		userRepo:       userRepo,
	}
}

func (p *Processor) HandleScreenshot(ctx context.Context, t *asynq.Task) error {
	var payload service.ScreenshotPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}

	log.Printf("Processing screenshot job=%s url=%s", payload.JobID, payload.URL)

	p.screenshotRepo.UpdateStatus(ctx, payload.JobID, model.StatusProcessing, "", 0, 0, "")

	format := payload.Format
	if format == "" {
		format = "png"
	}
	quality := payload.Quality
	if quality == 0 {
		quality = 85
	}

	imgData, durationMs, err := p.pool.Capture(CaptureOptions{
		URL:       payload.URL,
		Width:     payload.Width,
		Height:    payload.Height,
		DPR:       float64(payload.DPR),
		FullPage:  payload.FullPage,
		Format:    format,
		Quality:   quality,
		Device:    payload.Device,
		WaitUntil: payload.WaitUntil,
		WaitFor:   payload.WaitFor,
		DelayMs:   payload.DelayMs,
	})
	if err != nil {
		p.screenshotRepo.UpdateStatus(ctx, payload.JobID, model.StatusFailed, "", 0, 0, err.Error())
		return fmt.Errorf("capture failed: %w", err)
	}

	contentType := "image/png"
	if format == "jpeg" {
		contentType = "image/jpeg"
	}
	key := fmt.Sprintf("%s/%s.%s", payload.UserID, payload.JobID, format)
	fileURL, fileSize, err := p.storage.Upload(ctx, key, imgData, contentType)
	if err != nil {
		p.screenshotRepo.UpdateStatus(ctx, payload.JobID, model.StatusFailed, "", 0, durationMs, err.Error())
		return fmt.Errorf("upload failed: %w", err)
	}

	p.screenshotRepo.UpdateStatus(ctx, payload.JobID, model.StatusCompleted, fileURL, fileSize, durationMs, "")
	p.userRepo.IncrementUsage(ctx, payload.UserID)

	log.Printf("Completed screenshot job=%s duration=%dms size=%d", payload.JobID, durationMs, fileSize)
	return nil
}
