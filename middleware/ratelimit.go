package middleware

import (
	"context"
	"fmt"
	"net/http"
	"star_blog/config"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RateLimitMiddleware(rdb *redis.Client, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		key := fmt.Sprintf("rate_limit:%s", clientIP)

		ctx := context.Background()

		count, err := rdb.Get(ctx, key).Int()
		if err != nil && err != redis.Nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Rate limit check failed"})
			c.Abort()
			return
		}

		if count >= cfg.RateLimit.Requests {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
			c.Abort()
			return
		}

		if err == redis.Nil {
			rdb.Set(ctx, key, 1, time.Duration(cfg.RateLimit.Window)*time.Second)
		} else {
			rdb.Incr(ctx, key)
		}

		c.Next()
	}
}

func ArticleViewRateLimitMiddleware(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		key := fmt.Sprintf("article_view:%s", clientIP)

		ctx := context.Background()

		count, err := rdb.Get(ctx, key).Int()
		if err != nil && err != redis.Nil {
			c.Next()
			return
		}

		if count > 50 {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
			c.Abort()
			return
		}

		if err == redis.Nil {
			rdb.Set(ctx, key, 1, 60*time.Second)
		} else {
			rdb.Incr(ctx, key)
		}

		c.Next()
	}
}