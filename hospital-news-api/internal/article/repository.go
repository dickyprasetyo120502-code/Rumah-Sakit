package article

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Repository handles database operations for articles.
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new article Repository.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// FindAll returns paginated articles matching the given query filters.
func (r *Repository) FindAll(q ListArticleQuery) ([]Article, int64, error) {
	var articles []Article
	var total int64

	query := r.db.Model(&Article{}).Preload("Category").Preload("Author")

	if q.Search != "" {
		like := "%" + strings.TrimSpace(q.Search) + "%"
		query = query.Where("title ILIKE ? OR content ILIKE ?", like, like)
	}
	if q.CategoryID > 0 {
		query = query.Where("category_id = ?", q.CategoryID)
	}
	if q.Status != "" {
		query = query.Where("status = ?", q.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	allowedSort := map[string]string{
		"created_at":   "created_at",
		"updated_at":   "updated_at",
		"published_at": "published_at",
		"title":        "title",
	}
	sortCol, ok := allowedSort[q.SortBy]
	if !ok {
		sortCol = "created_at"
	}

	sortOrder := "DESC"
	if strings.ToUpper(q.SortOrder) == "ASC" {
		sortOrder = "ASC"
	}

	offset := (q.Page - 1) * q.Limit
	if err := query.Order(fmt.Sprintf("%s %s", sortCol, sortOrder)).
		Limit(q.Limit).
		Offset(offset).
		Find(&articles).Error; err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}

// FindByID returns an article by ID with Category and Author preloaded.
func (r *Repository) FindByID(id uint) (*Article, error) {
	var art Article
	if err := r.db.Preload("Category").Preload("Author").First(&art, id).Error; err != nil {
		return nil, err
	}
	return &art, nil
}

// CategoryExists checks whether a category with the given ID exists.
func (r *Repository) CategoryExists(categoryID uint) (bool, error) {
	var count int64
	if err := r.db.Table("categories").Where("id = ?", categoryID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// SlugExists checks whether an article slug is already in use (excluding excludeID).
func (r *Repository) SlugExists(s string, excludeID uint) (bool, error) {
	var count int64
	query := r.db.Model(&Article{}).Where("slug = ?", s)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// Create inserts a new article.
func (r *Repository) Create(art *Article) error {
	return r.db.Create(art).Error
}

// Update saves changes to an existing article.
func (r *Repository) Update(art *Article) error {
	return r.db.Save(art).Error
}

// Delete removes an article by ID.
func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&Article{}, id).Error
}

func (r *Repository) publicScope() *gorm.DB {
	now := time.Now()
	return r.db.Model(&Article{}).
		Where("(status = ? OR (status = ? AND published_at <= ?)) AND published_at <= ?",
			StatusPublished, StatusScheduled, now, now)
}

// FindPublicAll returns paginated published articles for public visitors.
func (r *Repository) FindPublicAll(q ListArticleQuery) ([]Article, int64, error) {
	var articles []Article
	var total int64

	query := r.publicScope().Preload("Category").Preload("Author")

	if q.Search != "" {
		like := "%" + strings.TrimSpace(q.Search) + "%"
		query = query.Where("title ILIKE ? OR content ILIKE ?", like, like)
	}
	if q.CategoryID > 0 {
		query = query.Where("category_id = ?", q.CategoryID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortOrder := "DESC"
	if strings.ToUpper(q.SortOrder) == "ASC" {
		sortOrder = "ASC"
	}

	offset := (q.Page - 1) * q.Limit
	if err := query.Order(fmt.Sprintf("published_at %s", sortOrder)).
		Limit(q.Limit).
		Offset(offset).
		Find(&articles).Error; err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}

// FindPublicBySlug returns a published article by its slug.
func (r *Repository) FindPublicBySlug(slug string) (*Article, error) {
	var art Article
	if err := r.publicScope().Preload("Category").Preload("Author").Where("slug = ?", slug).First(&art).Error; err != nil {
		return nil, err
	}
	return &art, nil
}

// FindPublicByCategorySlug returns paginated published articles for a category slug.
func (r *Repository) FindPublicByCategorySlug(catSlug string, page, limit int) ([]Article, int64, error) {
	var articles []Article
	var total int64

	query := r.publicScope().
		Joins("JOIN categories ON categories.id = articles.category_id").
		Where("categories.slug = ?", catSlug).
		Preload("Category").
		Preload("Author")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Order("articles.published_at DESC").Limit(limit).Offset(offset).Find(&articles).Error; err != nil {
		return nil, 0, err
	}
	return articles, total, nil
}

// FindLatestPublic returns the most recently published articles.
func (r *Repository) FindLatestPublic(limit int) ([]Article, error) {
	var articles []Article
	if err := r.publicScope().Preload("Category").Preload("Author").
		Order("published_at DESC").Limit(limit).Find(&articles).Error; err != nil {
		return nil, err
	}
	return articles, nil
}

// FindPopularPublic returns published articles ordered by view count descending.
func (r *Repository) FindPopularPublic(limit int) ([]Article, error) {
	var articles []Article
	if err := r.publicScope().
		Select("articles.*, COUNT(article_views.id) AS view_count").
		Joins("LEFT JOIN article_views ON article_views.article_id = articles.id").
		Group("articles.id").
		Preload("Category").
		Preload("Author").
		Order("view_count DESC, articles.published_at DESC").
		Limit(limit).
		Find(&articles).Error; err != nil {
		return nil, err
	}
	return articles, nil
}

// FindRelatedPublic returns up to `limit` published articles in the same category, excluding `excludeID`.
func (r *Repository) FindRelatedPublic(categoryID, excludeID uint, limit int) ([]Article, error) {
	var articles []Article
	if err := r.publicScope().Preload("Category").Preload("Author").
		Where("category_id = ? AND id <> ?", categoryID, excludeID).
		Order("published_at DESC").Limit(limit).Find(&articles).Error; err != nil {
		return nil, err
	}
	return articles, nil
}

// RecordView inserts a view record into article_views.
func (r *Repository) RecordView(articleID uint, ip, userAgent string) error {
	return r.db.Create(&ArticleView{
		ArticleID: articleID,
		IPAddress: ip,
		UserAgent: userAgent,
	}).Error
}
