package doctor

import (
	"net/http"
	"strconv"

	"hospital-news-api/pkg/response"

	"github.com/gin-gonic/gin"
)

// Handler handles HTTP requests for doctors.
type Handler struct {
	service *Service
}

// NewHandler creates a new doctor Handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetAllAdmin returns all doctors for admin (optionally filtered by poli_id).
func (h *Handler) GetAllAdmin(c *gin.Context) {
	poliID, _ := strconv.ParseUint(c.Query("poli_id"), 10, 64)
	docs, err := h.service.GetAll(uint(poliID), false)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Doctors retrieved successfully", docs)
}

// GetAllPublic returns active doctors for public visitors (optionally filtered by poli_id).
func (h *Handler) GetAllPublic(c *gin.Context) {
	poliID, _ := strconv.ParseUint(c.Query("poli_id"), 10, 64)
	docs, err := h.service.GetAll(uint(poliID), true)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Doctors retrieved successfully", docs)
}

// GetPublicByPoliSlug returns an active poli along with its active doctors.
func (h *Handler) GetPublicByPoliSlug(c *gin.Context) {
	p, docs, err := h.service.GetPublicByPoliSlug(c.Param("slug"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Poli and doctors retrieved successfully", gin.H{
		"poli":    p,
		"doctors": docs,
	})
}

// GetByID returns a single doctor by ID.
func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid doctor ID")
		return
	}

	d, err := h.service.GetByID(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Doctor retrieved successfully", d)
}

// Create creates a new doctor.
func (h *Handler) Create(c *gin.Context) {
	var req CreateDoctorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	d, err := h.service.Create(req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Doctor created successfully", d)
}

// Update updates an existing doctor.
func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid doctor ID")
		return
	}

	var req UpdateDoctorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	d, err := h.service.Update(uint(id), req)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "doctor not found" {
			status = http.StatusNotFound
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Doctor updated successfully", d)
}

// Delete removes a doctor by ID.
func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid doctor ID")
		return
	}

	if err := h.service.Delete(uint(id)); err != nil {
		status := http.StatusBadRequest
		if err.Error() == "doctor not found" {
			status = http.StatusNotFound
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Doctor deleted successfully", nil)
}
