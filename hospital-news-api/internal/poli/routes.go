package poli

import "github.com/gin-gonic/gin"

// RegisterAdminRoutes registers protected admin endpoints for poli management.
func RegisterAdminRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc, roleMiddleware gin.HandlerFunc) {
	polis := router.Group("/admin/polis")
	polis.Use(authMiddleware, roleMiddleware)
	{
		polis.GET("", handler.GetAllAdmin)
		polis.GET("/:id", handler.GetByID)
		polis.POST("", handler.Create)
		polis.PUT("/:id", handler.Update)
		polis.DELETE("/:id", handler.Delete)
	}
}

// RegisterPublicRoutes registers public endpoints for polis and their doctors.
func RegisterPublicRoutes(router *gin.RouterGroup, handler *Handler, doctorsByPoliSlug gin.HandlerFunc) {
	polis := router.Group("/polis")
	{
		polis.GET("", handler.GetAllPublic)
		polis.GET("/:slug/doctors", doctorsByPoliSlug)
	}
}
