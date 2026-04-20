package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/emisell/emisell-snapshot/internal/model"
)

type ScreenshotRepo struct {
	pool *pgxpool.Pool
}

func NewScreenshotRepo(pool *pgxpool.Pool) *ScreenshotRepo {
	return &ScreenshotRepo{pool: pool}
}

func (r *ScreenshotRepo) Create(ctx context.Context, s *model.Screenshot) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO screenshots (user_id, url, status, width, height, format, full_page, device, wait_for, delay_ms)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 RETURNING id, created_at`,
		s.UserID, s.URL, s.Status, s.Width, s.Height, s.Format, s.FullPage, s.Device, s.WaitFor, s.DelayMs).
		Scan(&s.ID, &s.CreatedAt)
}

func (r *ScreenshotRepo) UpdateStatus(ctx context.Context, id string, status model.ScreenshotStatus, fileURL string, fileSize int64, durationMs int, errMsg string) error {
	now := time.Now()
	_, err := r.pool.Exec(ctx,
		`UPDATE screenshots SET status = $2, file_url = $3, file_size = $4, duration_ms = $5, error_message = $6, completed_at = $7
		 WHERE id = $1`,
		id, status, fileURL, fileSize, durationMs, errMsg, now)
	return err
}

func (r *ScreenshotRepo) GetByID(ctx context.Context, id string) (*model.Screenshot, error) {
	var s model.Screenshot
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, url, status, file_path, file_url, file_size, width, height, format, full_page, device, wait_for, delay_ms, error_message, duration_ms, created_at, completed_at
		 FROM screenshots WHERE id = $1`, id).
		Scan(&s.ID, &s.UserID, &s.URL, &s.Status, &s.FilePath, &s.FileURL, &s.FileSize, &s.Width, &s.Height, &s.Format, &s.FullPage, &s.Device, &s.WaitFor, &s.DelayMs, &s.ErrorMessage, &s.DurationMs, &s.CreatedAt, &s.CompletedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}
