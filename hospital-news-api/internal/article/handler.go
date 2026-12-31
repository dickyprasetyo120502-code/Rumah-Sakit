package article

import (
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"hospital-news-api/pkg/response"

	"github.com/gin-gonic/gin"
)

// Handler handles HTTP requests for article management.
type Handler struct {
	service *Service
}

// NewHandler creates a new article Handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetAll returns paginated articles with search, filter, and sort.
func (h *Handler) GetAll(c *gin.Context) {
	var query ListArticleQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid query parameters: "+err.Error())
		return
	}

	res, err := h.service.GetAll(query)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Articles retrieved successfully", res)
}

// GetByID returns a single article by ID.
func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid article ID")
		return
	}

	art, err := h.service.GetByID(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Article retrieved successfully", art)
}

// Create creates a new article.
func (h *Handler) Create(c *gin.Context) {
	var req CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	authorID, _ := userIDVal.(uint)

	art, err := h.service.Create(authorID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Article created successfully", art)
}

// Update updates an existing article.
func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid article ID")
		return
	}

	var req UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	art, err := h.service.Update(uint(id), req)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "article not found" {
			status = http.StatusNotFound
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Article updated successfully", art)
}

// Delete removes an article by ID.
func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid article ID")
		return
	}

	if err := h.service.Delete(uint(id)); err != nil {
		status := http.StatusBadRequest
		if err.Error() == "article not found" {
			status = http.StatusNotFound
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Article deleted successfully", nil)
}

const maxThumbnailSize = 500 * 1024 // 500 KB

// UploadThumbnail handles multipart/form-data thumbnail upload for an article.
func (h *Handler) UploadThumbnail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid article ID")
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Image file is required (field name: file)")
		return
	}

	if fileHeader.Size > maxThumbnailSize {
		response.Error(c, http.StatusBadRequest, "File size exceeds 500KB limit")
		return
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowedExt := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".webp": "image/webp",
	}
	contentType, ok := allowedExt[ext]
	if !ok {
		response.Error(c, http.StatusBadRequest, "Invalid file format (allowed: .jpg, .jpeg, .png, .webp)")
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to open uploaded file")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to read uploaded file")
		return
	}

	art, err := h.service.UploadThumbnail(uint(id), data, ext, contentType)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "article not found" {
			status = http.StatusNotFound
		}
		response.Error(c, status, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Thumbnail uploaded successfully", art)
}

// DeleteThumbnail removes an article's thumbnail.
func (h *Handler) DeleteThumbnail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid article ID")
		return
	}

	art, err := h.service.DeleteThumbnail(uint(id))
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "article not found" {
			status = http.StatusNotFound
		}
		response.Error(c, status, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Thumbnail deleted successfully", art)
}

// Publish sets an article status to published.
func (h *Handler) Publish(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid article ID")
		return
	}

	art, err := h.service.Publish(uint(id))
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "article not found" {
			status = http.StatusNotFound
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Article published successfully", art)
}

// Unpublish reverts an article status back to draft.
func (h *Handler) Unpublish(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid article ID")
		return
	}

	art, err := h.service.Unpublish(uint(id))
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "article not found" {
			status = http.StatusNotFound
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Article unpublished successfully", art)
}

// Schedule sets an article status to scheduled for a future publication time.
func (h *Handler) Schedule(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid article ID")
		return
	}

	var req ScheduleArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	art, err := h.service.Schedule(uint(id), req.PublishedAt)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "article not found" {
			status = http.StatusNotFound
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Article scheduled successfully", art)
}
