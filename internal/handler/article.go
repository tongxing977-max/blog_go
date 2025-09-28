package handler

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
)

type ArticleListItem struct {
    ID      uint   `json:"id"`
    Title   string `json:"title"`
    Cover   string `json:"cover"`
    Describe string `json:"describe"`
}

type ArticleListResponse struct {
    Data  []ArticleListItem `json:"data"`
    Total int               `json:"total"`
}

// ArticleList is a stubbed endpoint to verify routing and response shape.
func ArticleList(c *gin.Context) {
    _ = c.Query("lanmu")
    pageStr := c.DefaultQuery("page", "1")
    pageSizeStr := c.DefaultQuery("pageSize", "10")
    _, _ = strconv.Atoi(pageStr)
    _, _ = strconv.Atoi(pageSizeStr)

    // Temporary static response; will be wired to Gorm models later.
    resp := ArticleListResponse{
        Data: []ArticleListItem{},
        Total: 0,
    }
    c.JSON(http.StatusOK, resp)
}


