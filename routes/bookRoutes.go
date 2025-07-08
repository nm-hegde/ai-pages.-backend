package routes

import (
	"bookstore/controllers"
	"bookstore/middlewares"

	"github.com/gin-gonic/gin"
)

func BookRoutes(router *gin.RouterGroup) {
	books := router.Group("/books") // `/api/v1/books`
	{
		books.GET("/", controllers.GetBooks)
		books.GET("/featured", controllers.GetFeaturedBooks)
		books.GET("/:id", controllers.GetBookContent)
		books.POST("/upload", controllers.UploadBook)
		books.GET("/:id/cover", controllers.GetBookCover)
		books.GET("/:id/pdf", controllers.GetBookPDF)

		books.Use(middlewares.AuthMiddleware())
		{
			books.POST("/:id/like", controllers.LikeBook)
			books.DELETE("/:id/unlike", controllers.UnlikeBook)
			books.POST("/:id/comment", controllers.AddComment)
		}
	}
}
