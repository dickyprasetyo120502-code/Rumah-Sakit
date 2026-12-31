package article

import "time"

// CreateArticleRequest represents the payload to create an article.
type CreateArticleRequest struct {
	Title      string `json:"title" binding:"required,min=3,max=255"`
	Content    string `json:"content" binding:"required,min=10"`
	Thumbnail  string `json:"thumbnail"`
	CategoryID uint   `json:"category_id" binding:"required"`
}

// UpdateArticleRequest represents the payload to update an article.
type UpdateArticleRequest struct {
	Title      string `json:"title" binding:"required,min=3,max=255"`
	Content    string `json:"content" binding:"required,min=10"`
	Thumbnail  string `json:"thumbnail"`
	CategoryID uint   `json:"category_id" binding:"required"`
}

// ListArticleQuery holds query parameters for searching, filtering, sorting, and pagination.
type ListArticleQuery struct {
	Search     string `form:"search"`
	CategoryID uint   `form:"category_id"`
	Status     string `form:"status"`
	SortBy     string `form:"sort_by"`
	SortOrder  string `form:"sort_order"`
	Page       int    `form:"page"`
	Limit      int    `form:"limit"`
}

// PaginatedArticles represents a paginated list of articles.
type PaginatedArticles struct {
	Items      []Article `json:"items"`
	Total      int64     `json:"total"`
	Page       int       `json:"page"`
	Limit      int       `json:"limit"`
	TotalPages int       `json:"total_pages"`
}

// ScheduleArticleRequest represents the payload to schedule an article for future publication.
type ScheduleArticleRequest struct {
	PublishedAt time.Time `json:"published_at" binding:"required"`
}
