package category

import "github.com/gin-gonic/gin"

// RegisterAdminRoutes registers protected admin endpoints for category management.
func RegisterAdminRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc, roleMiddleware gin.HandlerFunc) {
	categories := router.Group("/admin/categories")
	categories.Use(authMiddleware, roleMiddleware)
	{
		categories.GET("", handler.GetAll)
		categories.GET("/:id", handler.GetByID)
		categories.POST("", handler.Create)
		categories.PUT("/:id", handler.Update)
		categories.DELETE("/:id", handler.Delete)
	}
}

// RegisterPublicRoutes registers public endpoints for categories.
func RegisterPublicRoutes(router *gin.RouterGroup, handler *Handler, articlesByCategory gin.HandlerFunc) {
	categories := router.Group("/categories")
	{
		categories.GET("", handler.GetAll)
		categories.GET("/:slug/articles", articlesByCategory)
	}
}
