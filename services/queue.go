package services

import (
	"fmt"
	"star_blog/config"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

type QueueService struct {
	client *asynq.Client
	server *asynq.Server
	mux    *asynq.ServeMux
	logger *zap.Logger
	cfg    *config.Config
}

func NewQueueService(cfg *config.Config, logger *zap.Logger) *QueueService {
	redisAddr := fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port)

	redisOpt := asynq.RedisClientOpt{
		Addr:     redisAddr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	}

	client := asynq.NewClient(redisOpt)

	server := asynq.NewServer(
		redisOpt,
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
		},
	)

	mux := asynq.NewServeMux()

	return &QueueService{
		client: client,
		server: server,
		mux:    mux,
		logger: logger,
		cfg:    cfg,
	}
}

func (qs *QueueService) RegisterHandlers() {
	taskHandler := NewTaskHandler(qs.logger, qs.cfg)

	qs.mux.HandleFunc(TypeSaveImage, taskHandler.HandleSaveImageTask)
	qs.mux.HandleFunc(TypeProcessFile, taskHandler.HandleProcessFileTask)
	qs.mux.HandleFunc(TypeBatchTask, taskHandler.HandleBatchTask)
}

func (qs *QueueService) Start() error {
	qs.RegisterHandlers()
	qs.logger.Info("Starting Asynq server...")
	return qs.server.Run(qs.mux)
}

func (qs *QueueService) Stop() {
	qs.server.Shutdown()
	qs.client.Close()
}

func (qs *QueueService) GetClient() *asynq.Client {
	return qs.client
}

func (qs *QueueService) EnqueueSaveImage(imageData []byte, imagePath string) error {
	task, err := NewSaveImageTask(imageData, imagePath)
	if err != nil {
		return err
	}

	_, err = qs.client.Enqueue(task)
	return err
}

func (qs *QueueService) EnqueueProcessFile(fileID int) error {
	task, err := NewProcessFileTask(fileID)
	if err != nil {
		return err
	}

	_, err = qs.client.Enqueue(task)
	return err
}

func (qs *QueueService) EnqueueBatchTasks(batchID string, tasks []int) error {
	task, err := NewBatchTask(batchID, tasks)
	if err != nil {
		return err
	}

	_, err = qs.client.Enqueue(task)
	return err
}