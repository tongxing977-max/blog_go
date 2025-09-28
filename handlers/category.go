package handlers

import (
	"encoding/json"
	"star_blog/config"
	"star_blog/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CategoryHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewCategoryHandler(db *gorm.DB, cfg *config.Config) *CategoryHandler {
	return &CategoryHandler{
		db:  db,
		cfg: cfg,
	}
}

type CategoryResponse struct {
	ID         uint               `json:"id"`
	Label      string             `json:"label"`
	Children   []CategoryResponse `json:"children"`
	ArticleNum int                `json:"article_num"`
}

type CategoryTreeRequest struct {
	Token        string      `json:"token" binding:"required"`
	CategoryTree interface{} `json:"lanmu_tree" binding:"required"`
}

type CategoryDeleteRequest struct {
	Token string `json:"token" binding:"required"`
	ID    uint   `json:"id" binding:"required"`
}

func (h *CategoryHandler) GetCategories(c *gin.Context) {
	var categories []models.Category
	if err := h.db.Where("parent_id IS NULL").Preload("Children").Find(&categories).Error; err != nil {
		InternalErrorResponse(c, "database error")
		return
	}

	response := h.buildCategoryTree(categories)
	SuccessResponse(c, response)
}

func (h *CategoryHandler) buildCategoryTree(categories []models.Category) []CategoryResponse {
	var response []CategoryResponse

	for _, category := range categories {
		var articleCount int64
		h.db.Model(&models.Article{}).Where("category_id = ?", category.ID).Count(&articleCount)

		item := CategoryResponse{
			ID:         category.ID,
			Label:      category.Name,
			Children:   []CategoryResponse{},
			ArticleNum: int(articleCount),
		}

		if len(category.Children) > 0 {
			item.Children = h.buildCategoryTree(category.Children)
		}

		response = append(response, item)
	}

	return response
}

func (h *CategoryHandler) SaveCategoryTree(c *gin.Context) {
	var req CategoryTreeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequestResponse(c, "invalid request parameters")
		return
	}

	var token models.Token
	if err := h.db.Where("key = ?", req.Token).First(&token).Error; err != nil {
		UnauthorizedResponse(c, "nologin")
		return
	}

	treeData, err := json.Marshal(req.CategoryTree)
	if err != nil {
		BadRequestResponse(c, "invalid category tree format")
		return
	}

	var categoryTree []map[string]interface{}
	if err := json.Unmarshal(treeData, &categoryTree); err != nil {
		BadRequestResponse(c, "invalid category tree format")
		return
	}

	h.saveCategoryTree(categoryTree, nil)
	SuccessResponse(c, "ok")
}

func (h *CategoryHandler) saveCategoryTree(treeData []map[string]interface{}, parentID *uint) {
	for _, tree := range treeData {
		var savedCategory models.Category

		if id, ok := tree["id"].(float64); ok && id > 0 {
			h.db.Where("id = ?", uint(id)).First(&savedCategory)
			savedCategory.ParentID = parentID
			h.db.Save(&savedCategory)

			if children, ok := tree["children"].([]interface{}); ok && len(children) > 0 {
				childrenData := make([]map[string]interface{}, len(children))
				for i, child := range children {
					if childMap, ok := child.(map[string]interface{}); ok {
						childrenData[i] = childMap
					}
				}
				h.saveCategoryTree(childrenData, &savedCategory.ID)
			}
		} else {
			if label, ok := tree["label"].(string); ok {
				newCategory := models.Category{
					Name:     label,
					ParentID: parentID,
				}
				h.db.Create(&newCategory)

				if children, ok := tree["children"].([]interface{}); ok && len(children) > 0 {
					childrenData := make([]map[string]interface{}, len(children))
					for i, child := range children {
						if childMap, ok := child.(map[string]interface{}); ok {
							childrenData[i] = childMap
						}
					}
					h.saveCategoryTree(childrenData, &newCategory.ID)
				}
			}
		}
	}
}

func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	var req CategoryDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequestResponse(c, "invalid request parameters")
		return
	}

	var token models.Token
	if err := h.db.Where("key = ?", req.Token).First(&token).Error; err != nil {
		UnauthorizedResponse(c, "nologin")
		return
	}

	var category models.Category
	if err := h.db.Where("id = ?", req.ID).Preload("Children").First(&category).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			NotFoundResponse(c, "category not found")
			return
		}
		InternalErrorResponse(c, "database error")
		return
	}

	h.handleCategoryDeletion(&category)

	if err := h.db.Delete(&category).Error; err != nil {
		InternalErrorResponse(c, "failed to delete category")
		return
	}

	SuccessResponse(c, "ok")
}

func (h *CategoryHandler) handleCategoryDeletion(category *models.Category) {
	if category.ParentID != nil {
		for _, child := range category.Children {
			child.ParentID = category.ParentID
			h.db.Save(&child)
		}
	}
}