package dashboard

import "github.com/gin-gonic/gin"

// RegisterAdminRoutes registers protected admin endpoints for dashboard analytics.
func RegisterAdminRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc, roleMiddleware gin.HandlerFunc) {
	dash := router.Group("/admin/dashboard")
	dash.Use(authMiddleware, roleMiddleware)
	{
		dash.GET("/stats", handler.GetStats)
	}
}
