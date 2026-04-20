package model

import "time"

type ScreenshotStatus string

const (
	StatusPending    ScreenshotStatus = "pending"
	StatusProcessing ScreenshotStatus = "processing"
	StatusCompleted  ScreenshotStatus = "completed"
	StatusFailed     ScreenshotStatus = "failed"
)

// Valid wait_until values
const (
	WaitLoad             = "load"
	WaitDOMContentLoaded = "domcontentloaded"
	WaitNetworkIdle0     = "networkidle0"
	WaitNetworkIdle2     = "networkidle2"
)

type ScreenshotRequest struct {
	URL       string `json:"url"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	Format    string `json:"format,omitempty"`
	FullPage  bool   `json:"full_page,omitempty"`
	Device    string `json:"device,omitempty"`
	WaitUntil string `json:"wait_until,omitempty"`
	WaitFor   string `json:"wait_for,omitempty"` // CSS selector to wait for
	DelayMs   int    `json:"delay_ms,omitempty"`
	DPR       int    `json:"dpr,omitempty"`
	Quality   int    `json:"quality,omitempty"`
	Response  string `json:"response,omitempty"`
}

type Screenshot struct {
	ID           string           `json:"id"`
	UserID       string           `json:"user_id"`
	URL          string           `json:"url"`
	Status       ScreenshotStatus `json:"status"`
	FilePath     *string          `json:"file_path,omitempty"`
	FileURL      *string          `json:"file_url,omitempty"`
	FileSize     int64            `json:"file_size,omitempty"`
	Width        int              `json:"width"`
	Height       int              `json:"height"`
	Format       string           `json:"format"`
	FullPage     bool             `json:"full_page"`
	Device       *string          `json:"device,omitempty"`
	WaitFor      *string          `json:"wait_for,omitempty"`
	DelayMs      int              `json:"delay_ms"`
	ErrorMessage *string          `json:"error_message,omitempty"`
	DurationMs   int              `json:"duration_ms,omitempty"`
	CreatedAt    time.Time        `json:"created_at"`
	CompletedAt  *time.Time       `json:"completed_at,omitempty"`
}

type ScreenshotResponse struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	URL        string `json:"url,omitempty"`
	FileURL    string `json:"file_url,omitempty"`
	FileSize   int64  `json:"file_size,omitempty"`
	DurationMs int    `json:"duration_ms,omitempty"`
	Error      string `json:"error,omitempty"`
	CreatedAt  string `json:"created_at"`
}
