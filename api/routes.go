package api

import (
	"star_blog/config"
	"star_blog/handlers"
	"star_blog/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func SetupRoutes(db *gorm.DB, rdb *redis.Client, cfg *config.Config, logger *zap.Logger) *gin.Engine {
	r := gin.New()

	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.LoggerMiddleware(logger))
	r.Use(middleware.ErrorLoggerMiddleware(logger))
	r.Use(gin.Recovery())

	authHandler := handlers.NewAuthHandler(db, cfg)
	articleHandler := handlers.NewArticleHandler(db, rdb, cfg)
	categoryHandler := handlers.NewCategoryHandler(db, cfg)
	commentHandler := handlers.NewCommentHandler(db, cfg)
	interactionHandler := handlers.NewInteractionHandler(db, cfg)
	testHandler := handlers.NewTestHandler(db, rdb, cfg)

	api := r.Group("/api")
	api.Use(middleware.RateLimitMiddleware(rdb, cfg))
	{  
		api.GET("/hello", handlers.Hello)
		api.POST("/dweb_login", authHandler.Login)
		api.POST("/dweb_register", authHandler.Register)
		api.POST("/dweb_autoLogin", authHandler.AutoLogin)
		api.POST("/dweb_logout", authHandler.Logout)

		api.GET("/articleData", middleware.ArticleViewRateLimitMiddleware(rdb), articleHandler.GetArticle)
		api.POST("/add_article", articleHandler.CreateArticle)
		api.PUT("/add_article", articleHandler.UpdateArticle)
		api.GET("/articleList", articleHandler.GetArticleList)
		api.DELETE("/deleteArticle", articleHandler.DeleteArticle)
		api.GET("/get_article_id", articleHandler.GetLatestArticleID)

		api.GET("/dweb_lanmu", categoryHandler.GetCategories)
		api.PUT("/dweb_lanmu", categoryHandler.SaveCategoryTree)
		api.DELETE("/dweb_lanmu", categoryHandler.DeleteCategory)

		api.GET("/dwebPinglun", commentHandler.GetComments)
		api.POST("/dwebPinglun", commentHandler.CreateComment)

		api.POST("/userArticleInfo", interactionHandler.GetUserArticleInfo)
		api.POST("/articleLike", interactionHandler.ToggleLike)
		api.POST("/articleFavor", interactionHandler.ToggleFavorite)
		api.POST("/sendEmailCode", authHandler.SendEmailCode)

		api.GET("/test_redis", testHandler.TestRedis)
		api.GET("/test_celery", testHandler.TestCelery)
		api.GET("/check_batch_status_api", testHandler.CheckBatchStatus)
	}

	return r
}