package hospital

import (
	"net/http"
	"strconv"

	"hospital-news-api/pkg/response"

	"github.com/gin-gonic/gin"
)

// Handler handles HTTP requests for hospital profile, contacts, and facilities.
type Handler struct {
	service *Service
}

// NewHandler creates a new hospital Handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetProfile returns the hospital profile.
func (h *Handler) GetProfile(c *gin.Context) {
	p, err := h.service.GetProfile()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Hospital profile retrieved successfully", p)
}

// UpdateProfile updates the hospital profile.
func (h *Handler) UpdateProfile(c *gin.Context) {
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	p, err := h.service.UpdateProfile(req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Hospital profile updated successfully", p)
}

// SubmitContact handles public contact form submissions.
func (h *Handler) SubmitContact(c *gin.Context) {
	var req CreateContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	m, err := h.service.SubmitContact(req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Message sent successfully", m)
}

// GetAllContacts returns all contact messages for admin.
func (h *Handler) GetAllContacts(c *gin.Context) {
	list, err := h.service.GetAllContacts()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Contact messages retrieved successfully", list)
}

// MarkContactRead marks a contact message as read.
func (h *Handler) MarkContactRead(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid contact ID")
		return
	}
	if err := h.service.MarkContactRead(uint(id)); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Contact marked as read", nil)
}

// DeleteContact removes a contact message.
func (h *Handler) DeleteContact(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid contact ID")
		return
	}
	if err := h.service.DeleteContact(uint(id)); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Contact deleted successfully", nil)
}

// GetAllFacilitiesPublic returns active facilities for public visitors.
func (h *Handler) GetAllFacilitiesPublic(c *gin.Context) {
	list, err := h.service.GetAllFacilities(true)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Facilities retrieved successfully", list)
}

// GetAllFacilitiesAdmin returns all facilities for admin.
func (h *Handler) GetAllFacilitiesAdmin(c *gin.Context) {
	list, err := h.service.GetAllFacilities(false)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Facilities retrieved successfully", list)
}

// CreateFacility creates a new facility.
func (h *Handler) CreateFacility(c *gin.Context) {
	var req FacilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}
	f, err := h.service.CreateFacility(req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Facility created successfully", f)
}

// UpdateFacility updates an existing facility.
func (h *Handler) UpdateFacility(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid facility ID")
		return
	}
	var req FacilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}
	f, err := h.service.UpdateFacility(uint(id), req)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "facility not found" {
			status = http.StatusNotFound
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Facility updated successfully", f)
}

// DeleteFacility deletes a facility.
func (h *Handler) DeleteFacility(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid facility ID")
		return
	}
	if err := h.service.DeleteFacility(uint(id)); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "facility not found" {
			status = http.StatusNotFound
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Facility deleted successfully", nil)
}
