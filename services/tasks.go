package services

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"star_blog/config"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

const (
	TypeSaveImage    = "save_image"
	TypeProcessFile  = "process_file"
	TypeBatchTask    = "batch_task"
)

type ImagePayload struct {
	ImageData []byte `json:"image_data"`
	ImagePath string `json:"image_path"`
}

type FilePayload struct {
	FileID int `json:"file_id"`
}

type BatchPayload struct {
	BatchID string `json:"batch_id"`
	Tasks   []int  `json:"tasks"`
}

func NewSaveImageTask(imageData []byte, imagePath string) (*asynq.Task, error) {
	payload, err := json.Marshal(ImagePayload{
		ImageData: imageData,
		ImagePath: imagePath,
	})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeSaveImage, payload), nil
}

func NewProcessFileTask(fileID int) (*asynq.Task, error) {
	payload, err := json.Marshal(FilePayload{FileID: fileID})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeProcessFile, payload), nil
}

func NewBatchTask(batchID string, tasks []int) (*asynq.Task, error) {
	payload, err := json.Marshal(BatchPayload{
		BatchID: batchID,
		Tasks:   tasks,
	})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeBatchTask, payload), nil
}

type TaskHandler struct {
	logger *zap.Logger
	cfg    *config.Config
}

func NewTaskHandler(logger *zap.Logger, cfg *config.Config) *TaskHandler {
	return &TaskHandler{
		logger: logger,
		cfg:    cfg,
	}
}

func (h *TaskHandler) HandleSaveImageTask(ctx context.Context, t *asynq.Task) error {
	var payload ImagePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v", err)
	}

	dir := filepath.Dir(payload.ImagePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}

	if err := os.WriteFile(payload.ImagePath, payload.ImageData, 0644); err != nil {
		return fmt.Errorf("failed to save image: %v", err)
	}

	h.logger.Info("Image saved successfully", zap.String("path", payload.ImagePath))
	return nil
}

func (h *TaskHandler) HandleProcessFileTask(ctx context.Context, t *asynq.Task) error {
	var payload FilePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v", err)
	}

	h.logger.Info("Processing file", zap.Int("file_id", payload.FileID))

	return nil
}

func (h *TaskHandler) HandleBatchTask(ctx context.Context, t *asynq.Task) error {
	var payload BatchPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v", err)
	}

	h.logger.Info("Processing batch task",
		zap.String("batch_id", payload.BatchID),
		zap.Int("task_count", len(payload.Tasks)))

	for _, taskID := range payload.Tasks {
		h.logger.Info("Processing task in batch",
			zap.String("batch_id", payload.BatchID),
			zap.Int("task_id", taskID))
	}

	return nil
}