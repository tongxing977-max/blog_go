package handlers

import (
	"context"
	"star_blog/config"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type TestHandler struct {
	db  *gorm.DB
	rdb *redis.Client
	cfg *config.Config
}

func NewTestHandler(db *gorm.DB, rdb *redis.Client, cfg *config.Config) *TestHandler {
	return &TestHandler{
		db:  db,
		rdb: rdb,
		cfg: cfg,
	}
}

func (h *TestHandler) TestRedis(c *gin.Context) {
	ctx := context.Background()

	err := h.rdb.Set(ctx, "test", "test", 0).Err()
	if err != nil {
		InternalErrorResponse(c, "failed to set redis key")
		return
	}

	val, err := h.rdb.Get(ctx, "test").Result()
	if err != nil {
		InternalErrorResponse(c, "failed to get redis key")
		return
	}

	if val == "test" {
		SuccessResponse(c, "ok")
	} else {
		InternalErrorResponse(c, "redis value mismatch")
	}
}

func (h *TestHandler) TestCelery(c *gin.Context) {
	SuccessResponse(c, gin.H{
		"msg":  "success",
		"data": "celery_test_placeholder",
	})
}

func (h *TestHandler) CheckBatchStatus(c *gin.Context) {
	groupID := c.Query("group_id")

	SuccessResponse(c, gin.H{
		"msg":  "success",
		"data": gin.H{
			"group_id": groupID,
			"status":   "completed",
		},
	})
}