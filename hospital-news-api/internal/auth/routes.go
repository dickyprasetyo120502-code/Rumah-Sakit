package auth

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers public and protected auth endpoints.
func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/login", handler.Login)
		authGroup.POST("/refresh", handler.Refresh)

		protected := authGroup.Group("")
		protected.Use(authMiddleware)
		{
			protected.POST("/logout", handler.Logout)
			protected.GET("/me", handler.Me)
		}
	}
}
