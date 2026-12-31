package doctor

import "github.com/gin-gonic/gin"

// RegisterAdminRoutes registers protected admin endpoints for doctor management.
func RegisterAdminRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc, roleMiddleware gin.HandlerFunc) {
	doctors := router.Group("/admin/doctors")
	doctors.Use(authMiddleware, roleMiddleware)
	{
		doctors.GET("", handler.GetAllAdmin)
		doctors.GET("/:id", handler.GetByID)
		doctors.POST("", handler.Create)
		doctors.PUT("/:id", handler.Update)
		doctors.DELETE("/:id", handler.Delete)
	}
}

// RegisterPublicRoutes registers public endpoints for listing doctors.
func RegisterPublicRoutes(router *gin.RouterGroup, handler *Handler) {
	doctors := router.Group("/doctors")
	{
		doctors.GET("", handler.GetAllPublic)
	}
}
