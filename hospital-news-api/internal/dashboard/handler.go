package dashboard

import (
	"net/http"

	"hospital-news-api/pkg/response"

	"github.com/gin-gonic/gin"
)

// Handler handles HTTP requests for dashboard analytics.
type Handler struct {
	service *Service
}

// NewHandler creates a new dashboard Handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetStats returns aggregated dashboard statistics.
func (h *Handler) GetStats(c *gin.Context) {
	stats, err := h.service.GetStats()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Dashboard stats retrieved successfully", stats)
}
