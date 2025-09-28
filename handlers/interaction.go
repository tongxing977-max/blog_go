package handlers

import (
	"star_blog/config"
	"star_blog/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type InteractionHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewInteractionHandler(db *gorm.DB, cfg *config.Config) *InteractionHandler {
	return &InteractionHandler{
		db:  db,
		cfg: cfg,
	}
}

type InteractionRequest struct {
	Token     string `json:"token" binding:"required"`
	ArticleID uint   `json:"article_id" binding:"required"`
}

type UserArticleInfoResponse struct {
	Like    bool `json:"like"`
	Favor   bool `json:"favor"`
	Dashang bool `json:"dashang"`
}

func (h *InteractionHandler) GetUserArticleInfo(c *gin.Context) {
	var req InteractionRequest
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

	response := UserArticleInfoResponse{
		Like:    false,
		Favor:   false,
		Dashang: false,
	}

	var like models.Like
	if err := h.db.Where("user_id = ? AND article_id = ?", token.UserID, req.ArticleID).First(&like).Error; err == nil {
		response.Like = true
	}

	var favorite models.Favorite
	if err := h.db.Where("user_id = ? AND article_id = ?", token.UserID, req.ArticleID).First(&favorite).Error; err == nil {
		response.Favor = true
	}

	var payOrder models.PayOrder
	if err := h.db.Where("user_id = ? AND article_id = ? AND status = ?", token.UserID, req.ArticleID, true).First(&payOrder).Error; err == nil {
		response.Dashang = true
	}

	SuccessResponse(c, response)
}

func (h *InteractionHandler) ToggleLike(c *gin.Context) {
	var req InteractionRequest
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

	var like models.Like
	if err := h.db.Where("user_id = ? AND article_id = ?", token.UserID, req.ArticleID).First(&like).Error; err == nil {
		h.db.Delete(&like)
	} else {
		newLike := models.Like{
			UserID:    token.UserID,
			ArticleID: req.ArticleID,
		}
		h.db.Create(&newLike)
	}

	SuccessResponse(c, "ok")
}

func (h *InteractionHandler) ToggleFavorite(c *gin.Context) {
	var req InteractionRequest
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

	var favorite models.Favorite
	if err := h.db.Where("user_id = ? AND article_id = ?", token.UserID, req.ArticleID).First(&favorite).Error; err == nil {
		h.db.Delete(&favorite)
	} else {
		newFavorite := models.Favorite{
			UserID:    token.UserID,
			ArticleID: req.ArticleID,
		}
		h.db.Create(&newFavorite)
	}

	SuccessResponse(c, "ok")
}