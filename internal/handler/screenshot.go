package handler

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/emisell/emisell-snapshot/internal/model"
	"github.com/emisell/emisell-snapshot/internal/repository"
	"github.com/emisell/emisell-snapshot/internal/service"
)

type ScreenshotHandler struct {
	screenshotRepo *repository.ScreenshotRepo
	queue          *service.QueueService
}

func NewScreenshotHandler(ssRepo *repository.ScreenshotRepo, queue *service.QueueService) *ScreenshotHandler {
	return &ScreenshotHandler{
		screenshotRepo: ssRepo,
		queue:          queue,
	}
}

func (h *ScreenshotHandler) Take(c fiber.Ctx) error {
	user := c.Locals("user").(*model.User)

	var req model.ScreenshotRequest

	// Try JSON body first, then query params
	if c.Method() == "POST" {
		c.Bind().JSON(&req)
	}

	// Override with query params if present
	if url := c.Query("url"); url != "" {
		req.URL = url
	}
	if format := c.Query("format"); format != "" {
		req.Format = format
	}
	if device := c.Query("device"); device != "" {
		req.Device = device
	}
	if waitFor := c.Query("wait_for"); waitFor != "" {
		req.WaitFor = waitFor
	}
	if waitUntil := c.Query("wait_until"); waitUntil != "" {
		req.WaitUntil = waitUntil
	}

	if req.URL == "" {
		return c.Status(400).JSON(fiber.Map{"error": "url is required"})
	}

	// Defaults
	if req.Width == 0 {
		req.Width = 1280
	}
	if req.Height == 0 {
		req.Height = 720
	}
	if req.Format == "" {
		req.Format = "png"
	}
	if req.Quality == 0 {
		req.Quality = 85
	}
	if req.Response == "" {
		req.Response = "json"
	}

	// Validate format
	if req.Format != "png" && req.Format != "jpeg" {
		return c.Status(400).JSON(fiber.Map{"error": "format must be 'png' or 'jpeg'"})
	}

	// Validate wait_until
	if req.WaitUntil != "" {
		validWaits := map[string]bool{
			"load": true, "domcontentloaded": true,
			"networkidle0": true, "networkidle2": true,
		}
		if !validWaits[req.WaitUntil] {
			return c.Status(400).JSON(fiber.Map{
				"error":         "invalid wait_until value",
				"valid_values":  []string{"load", "domcontentloaded", "networkidle0", "networkidle2"},
			})
		}
	}

	// Validate device
	if req.Device != "" {
		if _, ok := model.GetDevice(req.Device); !ok {
			return c.Status(400).JSON(fiber.Map{
				"error":   "unknown device",
				"devices": model.ListDeviceNames(),
			})
		}
	}

	// Create screenshot record
	ss := &model.Screenshot{
		UserID:   user.ID,
		URL:      req.URL,
		Status:   model.StatusPending,
		Width:    req.Width,
		Height:   req.Height,
		Format:   req.Format,
		FullPage: req.FullPage,
		Device:   &req.Device,
		WaitFor:  &req.WaitFor,
		DelayMs:  req.DelayMs,
	}

	if err := h.screenshotRepo.Create(c.Context(), ss); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to create job"})
	}

	// Enqueue task
	err := h.queue.Enqueue(service.ScreenshotPayload{
		JobID:     ss.ID,
		UserID:    user.ID,
		URL:       req.URL,
		Width:     req.Width,
		Height:    req.Height,
		Format:    req.Format,
		FullPage:  req.FullPage,
		Device:    req.Device,
		WaitUntil: req.WaitUntil,
		WaitFor:   req.WaitFor,
		DelayMs:   req.DelayMs,
		DPR:       req.DPR,
		Quality:   req.Quality,
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to enqueue job"})
	}

	return c.Status(202).JSON(fiber.Map{
		"id":         ss.ID,
		"status":     "pending",
		"url":        req.URL,
		"created_at": ss.CreatedAt,
		"poll_url":   fmt.Sprintf("/v1/screenshots/%s", ss.ID),
	})
}

func (h *ScreenshotHandler) GetStatus(c fiber.Ctx) error {
	id := c.Params("id")
	ss, err := h.screenshotRepo.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "screenshot not found"})
	}

	resp := model.ScreenshotResponse{
		ID:         ss.ID,
		Status:     string(ss.Status),
		URL:        ss.URL,
		DurationMs: ss.DurationMs,
		CreatedAt:  ss.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if ss.FileURL != nil {
		resp.FileURL = *ss.FileURL
	}
	resp.FileSize = ss.FileSize
	if ss.ErrorMessage != nil {
		resp.Error = *ss.ErrorMessage
	}

	return c.JSON(resp)
}

func (h *ScreenshotHandler) ListDevices(c fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"devices":    model.ListDevices(),
		"total":      len(model.Devices),
	})
}
