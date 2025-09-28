package server

import (
    "github.com/gin-gonic/gin"
    "star_blog/internal/config"
    "star_blog/internal/handler"
)

func NewRouter(cfg config.Config) *gin.Engine {
    gin.SetMode(cfg.GinMode)
    r := gin.New()
    r.Use(gin.Recovery())

    api := r.Group("/api")
    {
        api.GET("/healthz", handler.Health)
        api.GET("/article/list", handler.ArticleList)
    }

    return r
}


