package dashboard

import "gorm.io/gorm"

// Repository handles aggregated database queries for dashboard analytics.
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new dashboard Repository.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// GetStats fetches counts, latest articles, and most viewed articles.
func (r *Repository) GetStats() (*StatsResponse, error) {
	var stats StatsResponse

	if err := r.db.Table("articles").Count(&stats.TotalArticles).Error; err != nil {
		return nil, err
	}
	if err := r.db.Table("articles").Where("status = ?", "published").Count(&stats.PublishedArticles).Error; err != nil {
		return nil, err
	}
	if err := r.db.Table("articles").Where("status = ?", "draft").Count(&stats.DraftArticles).Error; err != nil {
		return nil, err
	}
	if err := r.db.Table("articles").Where("status = ?", "scheduled").Count(&stats.ScheduledArticles).Error; err != nil {
		return nil, err
	}
	if err := r.db.Table("categories").Count(&stats.TotalCategories).Error; err != nil {
		return nil, err
	}
	if err := r.db.Table("article_views").Count(&stats.TotalViews).Error; err != nil {
		return nil, err
	}

	if err := r.db.Table("articles").
		Select("articles.id, articles.title, articles.slug, articles.status, articles.published_at, articles.created_at, COUNT(article_views.id) AS view_count").
		Joins("LEFT JOIN article_views ON article_views.article_id = articles.id").
		Group("articles.id").
		Order("articles.created_at DESC").
		Limit(5).
		Scan(&stats.LatestArticles).Error; err != nil {
		return nil, err
	}

	if err := r.db.Table("articles").
		Select("articles.id, articles.title, articles.slug, articles.status, articles.published_at, articles.created_at, COUNT(article_views.id) AS view_count").
		Joins("LEFT JOIN article_views ON article_views.article_id = articles.id").
		Group("articles.id").
		Order("view_count DESC, articles.created_at DESC").
		Limit(5).
		Scan(&stats.PopularArticles).Error; err != nil {
		return nil, err
	}

	return &stats, nil
}
