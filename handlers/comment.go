package handlers

import (
	"star_blog/config"
	"star_blog/models"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CommentHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewCommentHandler(db *gorm.DB, cfg *config.Config) *CommentHandler {
	return &CommentHandler{
		db:  db,
		cfg: cfg,
	}
}

type CommentRequest struct {
	ArticleID uint   `json:"article_id" binding:"required"`
	Text      string `json:"text" binding:"required"`
	Token     string `json:"token" binding:"required"`
}

type CommentListRequest struct {
	ArticleID string `form:"article_id" binding:"required"`
	Page      int    `form:"page" binding:"required"`
	PageSize  int    `form:"pagesize" binding:"required"`
}

type CommentResponse struct {
	NickName string `json:"nickName"`
	Text     string `json:"text"`
}

func (h *CommentHandler) GetComments(c *gin.Context) {
	var req CommentListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		BadRequestResponse(c, "invalid request parameters")
		return
	}

	articleID, err := strconv.ParseUint(req.ArticleID, 10, 32)
	if err != nil {
		BadRequestResponse(c, "invalid article_id")
		return
	}

	var total int64
	h.db.Model(&models.Comment{}).Where("article_id = ?", articleID).Count(&total)

	offset := (req.Page - 1) * req.PageSize
	var comments []models.Comment
	if err := h.db.Where("article_id = ?", articleID).
		Preload("User").
		Order("id DESC").
		Offset(offset).
		Limit(req.PageSize).
		Find(&comments).Error; err != nil {
		InternalErrorResponse(c, "database error")
		return
	}

	var response []CommentResponse
	for _, comment := range comments {
		response = append(response, CommentResponse{
			NickName: comment.User.Username,
			Text:     comment.Text,
		})
	}

	c.JSON(200, gin.H{
		"data":  response,
		"total": total,
	})
}

func (h *CommentHandler) CreateComment(c *gin.Context) {
	var req CommentRequest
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
		if err == gorm.ErrRecordNotFound {
			NotFoundResponse(c, "article not found")
			return
		}
		InternalErrorResponse(c, "database error")
		return
	}

	comment := models.Comment{
		UserID:    token.UserID,
		ArticleID: req.ArticleID,
		Text:      req.Text,
	}

	if err := h.db.Create(&comment).Error; err != nil {
		InternalErrorResponse(c, "failed to create comment")
		return
	}

	SuccessResponse(c, "ok")
}