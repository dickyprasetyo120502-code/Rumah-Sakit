package poli

import (
	"net/http"
	"strconv"

	"hospital-news-api/pkg/response"

	"github.com/gin-gonic/gin"
)

// Handler handles HTTP requests for polis.
type Handler struct {
	service *Service
}

// NewHandler creates a new poli Handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetAllAdmin returns all polis for admin.
func (h *Handler) GetAllAdmin(c *gin.Context) {
	polis, err := h.service.GetAll(false)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Polis retrieved successfully", polis)
}

// GetAllPublic returns active polis for public visitors.
func (h *Handler) GetAllPublic(c *gin.Context) {
	polis, err := h.service.GetAll(true)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Polis retrieved successfully", polis)
}

// GetByID returns a single poli by ID.
func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid poli ID")
		return
	}

	p, err := h.service.GetByID(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Poli retrieved successfully", p)
}

// Create creates a new poli.
func (h *Handler) Create(c *gin.Context) {
	var req CreatePoliRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	p, err := h.service.Create(req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Poli created successfully", p)
}

// Update updates an existing poli.
func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid poli ID")
		return
	}

	var req UpdatePoliRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	p, err := h.service.Update(uint(id), req)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "poli not found" {
			status = http.StatusNotFound
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Poli updated successfully", p)
}

// Delete removes a poli by ID.
func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid poli ID")
		return
	}

	if err := h.service.Delete(uint(id)); err != nil {
		status := http.StatusBadRequest
		if err.Error() == "poli not found" {
			status = http.StatusNotFound
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Poli deleted successfully", nil)
}
