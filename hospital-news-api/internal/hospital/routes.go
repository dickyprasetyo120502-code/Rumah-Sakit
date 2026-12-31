package hospital

import "github.com/gin-gonic/gin"

// RegisterPublicRoutes registers public endpoints for hospital profile, contact form, and facilities.
func RegisterPublicRoutes(router *gin.RouterGroup, handler *Handler) {
	router.GET("/profile", handler.GetProfile)
	router.POST("/contact", handler.SubmitContact)
	router.GET("/facilities", handler.GetAllFacilitiesPublic)
}

// RegisterAdminRoutes registers protected admin endpoints for hospital profile, contacts, and facilities.
func RegisterAdminRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc, roleMiddleware gin.HandlerFunc) {
	admin := router.Group("/admin")
	admin.Use(authMiddleware, roleMiddleware)
	{
		admin.PUT("/profile", handler.UpdateProfile)

		admin.GET("/contacts", handler.GetAllContacts)
		admin.PATCH("/contacts/:id/read", handler.MarkContactRead)
		admin.DELETE("/contacts/:id", handler.DeleteContact)

		admin.GET("/facilities", handler.GetAllFacilitiesAdmin)
		admin.POST("/facilities", handler.CreateFacility)
		admin.PUT("/facilities/:id", handler.UpdateFacility)
		admin.DELETE("/facilities/:id", handler.DeleteFacility)
	}
}
