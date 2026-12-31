package dashboard

import "time"

// ArticleSummary represents a lightweight article item for dashboard lists.
type ArticleSummary struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Status      string     `json:"status"`
	ViewCount   int64      `json:"view_count"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// StatsResponse represents the aggregated analytics for the Admin Dashboard.
type StatsResponse struct {
	TotalArticles     int64            `json:"total_articles"`
	PublishedArticles int64            `json:"published_articles"`
	DraftArticles     int64            `json:"draft_articles"`
	ScheduledArticles int64            `json:"scheduled_articles"`
	TotalCategories   int64            `json:"total_categories"`
	TotalViews        int64            `json:"total_views"`
	LatestArticles    []ArticleSummary `json:"latest_articles"`
	PopularArticles   []ArticleSummary `json:"popular_articles"`
}
