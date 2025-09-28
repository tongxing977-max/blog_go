package handlers

import (
	"context"
	"net/http"
	"star_blog/config"
	"star_blog/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ArticleHandler struct {
	db  *gorm.DB
	rdb *redis.Client
	cfg *config.Config
}

func NewArticleHandler(db *gorm.DB, rdb *redis.Client, cfg *config.Config) *ArticleHandler {
	return &ArticleHandler{
		db:  db,
		rdb: rdb,
		cfg: cfg,
	}
}

type ArticleRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"describe"`
	Cover       string `json:"cover"`
	Content     string `json:"content" binding:"required"`
	Token       string `json:"token" binding:"required"`
}

type ArticleUpdateRequest struct {
	ArticleID  uint   `json:"article_id" binding:"required"`
	CategoryID uint   `json:"lanmu_id" binding:"required"`
	Token      string `json:"token" binding:"required"`
}

type ArticleListRequest struct {
	Page     int    `form:"page" binding:"required"`
	PageSize int    `form:"pageSize" binding:"required"`
	Category string `form:"lanmu"`
}

type ArticleResponse struct {
	Title       string `json:"title"`
	Cover       string `json:"cover"`
	Description string `json:"describe"`
	Content     string `json:"content"`
	NickName    string `json:"nickName"`
	Category    string `json:"lanmu"`
	PreID       uint   `json:"pre_id"`
	NextID      uint   `json:"next_id"`
}

type ArticleListItem struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Cover       string    `json:"cover"`
	Description string    `json:"describe"`
	ViewCount   int       `json:"view_count"`
	NickName    string    `json:"nickName"`
	Category    string    `json:"lanmu"`
	CreatedAt   time.Time `json:"created_at"`
}

func (h *ArticleHandler) GetArticle(c *gin.Context) {
	clientIP := c.ClientIP()

	ctx := context.Background()
	count, err := h.rdb.Get(ctx, clientIP).Int()
	if err == nil && count > 50 {
		ErrorResponse(c, http.StatusTooManyRequests, "error")
		return
	}

	if err == redis.Nil {
		h.rdb.Set(ctx, clientIP, 1, 60*time.Second)
	} else {
		h.rdb.Incr(ctx, clientIP)
	}

	articleIDStr := c.Query("article_id")
	articleID, err := strconv.ParseUint(articleIDStr, 10, 32)
	if err != nil {
		BadRequestResponse(c, "invalid article_id")
		return
	}

	var article models.Article
	if err := h.db.Preload("User").Preload("Category").Where("id = ?", articleID).First(&article).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			BadRequestResponse(c, "no article exist")
			return
		}
		InternalErrorResponse(c, "database error")
		return
	}

	hotArticle, err := h.rdb.Get(ctx, "hot_article").Int()
	if err == nil {
		var maxViewArticle models.Article
		h.db.Order("view_count DESC").First(&maxViewArticle)
		if hotArticle < maxViewArticle.ViewCount {
			h.rdb.Set(ctx, "hot_article", maxViewArticle.ViewCount, 0)
		}
	}

	article.ViewCount++
	h.db.Save(&article)

	response := ArticleResponse{
		Title:       article.Title,
		Cover:       article.Cover,
		Description: article.Description,
		Content:     article.Content,
		NickName:    article.User.Username,
		Category:    "",
		PreID:       0,
		NextID:      0,
	}

	if article.Category != nil {
		response.Category = article.Category.Name
	}

	var preArticle models.Article
	if err := h.db.Where("id < ?", articleID).Order("id DESC").First(&preArticle).Error; err == nil {
		response.PreID = preArticle.ID
	}

	var nextArticle models.Article
	if err := h.db.Where("id > ?", articleID).Order("id ASC").First(&nextArticle).Error; err == nil {
		response.NextID = nextArticle.ID
	}

	SuccessResponse(c, response)
}

func (h *ArticleHandler) CreateArticle(c *gin.Context) {
	var req ArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequestResponse(c, "invalid request parameters")
		return
	}

	var token models.Token
	if err := h.db.Where("key = ?", req.Token).Preload("User").First(&token).Error; err != nil {
		UnauthorizedResponse(c, "nologin")
		return
	}

	if req.Title == "" {
		BadRequestResponse(c, "noTitle")
		return
	}

	article := models.Article{
		Title:       req.Title,
		Description: req.Description,
		Cover:       req.Cover,
		Content:     req.Content,
		UserID:      token.UserID,
	}

	if err := h.db.Create(&article).Error; err != nil {
		InternalErrorResponse(c, "failed to create article")
		return
	}

	SuccessResponse(c, "ok")
}

func (h *ArticleHandler) UpdateArticle(c *gin.Context) {
	var req ArticleUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequestResponse(c, "invalid request parameters")
		return
	}

	var token models.Token
	if err := h.db.Where("key = ?", req.Token).First(&token).Error; err != nil {
		UnauthorizedResponse(c, "nologin")
		return
	}

	var article models.Article
	if err := h.db.Where("id = ?", req.ArticleID).First(&article).Error; err != nil {
		NotFoundResponse(c, "article not found")
		return
	}

	article.CategoryID = &req.CategoryID
	if err := h.db.Save(&article).Error; err != nil {
		InternalErrorResponse(c, "failed to update article")
		return
	}

	SuccessResponse(c, "ok")
}

func (h *ArticleHandler) GetArticleList(c *gin.Context) {
	var req ArticleListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		BadRequestResponse(c, "invalid request parameters")
		return
	}

	query := h.db.Model(&models.Article{}).Preload("User").Preload("Category")

	switch req.Category {
	case "all":
		// 不添加额外条件
	case "nobelong":
		query = query.Where("category_id IS NULL")
	default:
		if req.Category != "" {
			query = query.Joins("JOIN categories ON articles.category_id = categories.id").
				Where("categories.name = ?", req.Category)
		}
	}

	var total int64
	query.Count(&total)

	offset := (req.Page - 1) * req.PageSize
	var articles []models.Article
	if err := query.Offset(offset).Limit(req.PageSize).Order("id DESC").Find(&articles).Error; err != nil {
		InternalErrorResponse(c, "database error")
		return
	}

	var response []ArticleListItem
	for _, article := range articles {
		item := ArticleListItem{
			ID:          article.ID,
			Title:       article.Title,
			Cover:       article.Cover,
			Description: article.Description,
			ViewCount:   article.ViewCount,
			NickName:    article.User.Username,
			Category:    "",
			CreatedAt:   article.CreatedAt,
		}

		if article.Category != nil {
			item.Category = article.Category.Name
		}

		response = append(response, item)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  response,
		"total": total,
	})
}

func (h *ArticleHandler) DeleteArticle(c *gin.Context) {
	articleIDStr := c.PostForm("id")
	token := c.PostForm("token")

	articleID, err := strconv.ParseUint(articleIDStr, 10, 32)
	if err != nil {
		BadRequestResponse(c, "invalid article_id")
		return
	}

	var userToken models.Token
	if err := h.db.Where("key = ?", token).Preload("User").First(&userToken).Error; err != nil {
		UnauthorizedResponse(c, "noLogin")
		return
	}

	if err := h.db.Delete(&models.Article{}, articleID).Error; err != nil {
		InternalErrorResponse(c, "failed to delete article")
		return
	}

	SuccessResponse(c, "ok")
}

func (h *ArticleHandler) GetLatestArticleID(c *gin.Context) {
	hotArticle := c.Query("hot_article")

	if hotArticle == "true" {
		var article models.Article
		if err := h.db.Order("view_count DESC").First(&article).Error; err != nil {
			InternalErrorResponse(c, "database error")
			return
		}

		item := ArticleListItem{
			ID:          article.ID,
			Title:       article.Title,
			Cover:       article.Cover,
			Description: article.Description,
			ViewCount:   article.ViewCount,
			CreatedAt:   article.CreatedAt,
		}

		c.JSON(http.StatusOK, gin.H{
			"msg":  "success",
			"data": item,
		})
		return
	}

	var article models.Article
	if err := h.db.Order("id DESC").First(&article).Error; err != nil {
		InternalErrorResponse(c, "database error")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id": article.ID,
	})
}