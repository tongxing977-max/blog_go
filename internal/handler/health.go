package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "star_blog/internal/db"
)

func Health(c *gin.Context) {
    if err := db.GetDB().Exec("SELECT 1").Error; err != nil {
        c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded", "db": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"status": "ok"})
}


