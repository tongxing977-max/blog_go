package services

import (
	"context"
	"encoding/json"
	"fmt"
	"star_blog/config"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type CacheService struct {
	client *redis.Client
	logger *zap.Logger
	cfg    *config.Config
}

func NewCacheService(client *redis.Client, logger *zap.Logger, cfg *config.Config) *CacheService {
	return &CacheService{
		client: client,
		logger: logger,
		cfg:    cfg,
	}
}

func (cs *CacheService) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	err = cs.client.Set(ctx, key, jsonData, expiration).Err()
	if err != nil {
		cs.logger.Error("Failed to set cache", zap.String("key", key), zap.Error(err))
		return err
	}

	cs.logger.Debug("Cache set", zap.String("key", key))
	return nil
}

func (cs *CacheService) Get(ctx context.Context, key string, dest interface{}) error {
	val, err := cs.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("key not found: %s", key)
		}
		cs.logger.Error("Failed to get cache", zap.String("key", key), zap.Error(err))
		return err
	}

	err = json.Unmarshal([]byte(val), dest)
	if err != nil {
		return fmt.Errorf("failed to unmarshal value: %w", err)
	}

	cs.logger.Debug("Cache get", zap.String("key", key))
	return nil
}

func (cs *CacheService) Delete(ctx context.Context, key string) error {
	err := cs.client.Del(ctx, key).Err()
	if err != nil {
		cs.logger.Error("Failed to delete cache", zap.String("key", key), zap.Error(err))
		return err
	}

	cs.logger.Debug("Cache deleted", zap.String("key", key))
	return nil
}

func (cs *CacheService) Exists(ctx context.Context, key string) (bool, error) {
	exists, err := cs.client.Exists(ctx, key).Result()
	if err != nil {
		cs.logger.Error("Failed to check cache existence", zap.String("key", key), zap.Error(err))
		return false, err
	}

	return exists > 0, nil
}

func (cs *CacheService) Increment(ctx context.Context, key string) (int64, error) {
	val, err := cs.client.Incr(ctx, key).Result()
	if err != nil {
		cs.logger.Error("Failed to increment cache", zap.String("key", key), zap.Error(err))
		return 0, err
	}

	cs.logger.Debug("Cache incremented", zap.String("key", key), zap.Int64("value", val))
	return val, nil
}

func (cs *CacheService) SetWithNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return false, fmt.Errorf("failed to marshal value: %w", err)
	}

	result, err := cs.client.SetNX(ctx, key, jsonData, expiration).Result()
	if err != nil {
		cs.logger.Error("Failed to set cache with NX", zap.String("key", key), zap.Error(err))
		return false, err
	}

	cs.logger.Debug("Cache set with NX", zap.String("key", key), zap.Bool("success", result))
	return result, nil
}

func (cs *CacheService) GetHotArticle(ctx context.Context) (int, error) {
	key := "hot_article"
	val, err := cs.client.Get(ctx, key).Int()
	if err != nil {
		if err == redis.Nil {
			return 0, nil
		}
		return 0, err
	}
	return val, nil
}

func (cs *CacheService) SetHotArticle(ctx context.Context, viewCount int) error {
	key := "hot_article"
	return cs.client.Set(ctx, key, viewCount, 0).Err()
}

func (cs *CacheService) SetBatchJobInfo(ctx context.Context, groupID string, total int, status string) error {
	totalKey := fmt.Sprintf("batch_job:%s:total", groupID)
	statusKey := fmt.Sprintf("batch_job:%s:status", groupID)

	pipe := cs.client.Pipeline()
	pipe.Set(ctx, totalKey, total, 24*time.Hour)
	pipe.Set(ctx, statusKey, status, 24*time.Hour)

	_, err := pipe.Exec(ctx)
	return err
}

func (cs *CacheService) GetBatchJobInfo(ctx context.Context, groupID string) (int, string, error) {
	totalKey := fmt.Sprintf("batch_job:%s:total", groupID)
	statusKey := fmt.Sprintf("batch_job:%s:status", groupID)

	pipe := cs.client.Pipeline()
	totalCmd := pipe.Get(ctx, totalKey)
	statusCmd := pipe.Get(ctx, statusKey)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, "", err
	}

	total, err := totalCmd.Int()
	if err != nil {
		total = 0
	}

	status, err := statusCmd.Result()
	if err != nil {
		status = "unknown"
	}

	return total, status, nil
}