package router

import (
	"awesomeProject1/middleware"
	comment "awesomeProject1/server"
	post "awesomeProject1/server"
	upload "awesomeProject1/server"
	visitor "awesomeProject1/server"
	"net/http"

	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())
	router.StaticFS("/static", http.Dir("static"))
	api := router.Group("/api")
	{
		api.POST("/login", visitor.Login)
		api.POST("/logout", visitor.Logout)
		api.GET("/article/list", visitor.Home)
		api.GET("/article/:id", post.GetPost)
		api.GET("/comment/list", post.GetComment)
		api.GET("/article/search", post.SearchArticle)
	}
	api2 := router.Group("/api", middleware.JwtAuthMiddleware)
	{
		api2.POST("/article/publish", post.PublishArticle)
		api2.POST("/article/save", post.SavePost)
		api2.POST("/upload", upload.UploadImage)
		api2.POST("comment/create", comment.CreateComment)
		api2.GET("article/drafts", post.DraftPost)
	}
	return router
}
