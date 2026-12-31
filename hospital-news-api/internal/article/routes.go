package article

import "github.com/gin-gonic/gin"

// RegisterAdminRoutes registers protected admin endpoints for article management.
func RegisterAdminRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc, roleMiddleware gin.HandlerFunc) {
	articles := router.Group("/admin/articles")
	articles.Use(authMiddleware, roleMiddleware)
	{
		articles.GET("", handler.GetAll)
		articles.GET("/:id", handler.GetByID)
		articles.POST("", handler.Create)
		articles.PUT("/:id", handler.Update)
		articles.DELETE("/:id", handler.Delete)
		articles.POST("/:id/thumbnail", handler.UploadThumbnail)
		articles.DELETE("/:id/thumbnail", handler.DeleteThumbnail)
		articles.PATCH("/:id/publish", handler.Publish)
		articles.PATCH("/:id/unpublish", handler.Unpublish)
		articles.PATCH("/:id/schedule", handler.Schedule)
	}
}

// RegisterPublicRoutes registers public endpoints for reading published news.
func RegisterPublicRoutes(router *gin.RouterGroup, handler *Handler) {
	articles := router.Group("/articles")
	{
		articles.GET("", handler.GetPublicAll)
		articles.GET("/latest", handler.GetLatestPublic)
		articles.GET("/popular", handler.GetPopularPublic)
		articles.GET("/:slug", handler.GetPublicBySlug)
	}
}
