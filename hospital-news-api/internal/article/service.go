package article

import (
	"errors"
	"fmt"
	"math"
	"time"

	"hospital-news-api/pkg/slug"
	"hospital-news-api/pkg/storage"

	"gorm.io/gorm"
)

// Service implements business logic for article management.
type Service struct {
	repo    *Repository
	storage *storage.SupabaseStorage
}

// NewService creates a new article Service.
func NewService(repo *Repository, store *storage.SupabaseStorage) *Service {
	return &Service{repo: repo, storage: store}
}

// GetAll returns paginated articles with search, filter, and sort.
func (s *Service) GetAll(q ListArticleQuery) (*PaginatedArticles, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.Limit < 1 || q.Limit > 100 {
		q.Limit = 10
	}

	items, total, err := s.repo.FindAll(q)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(q.Limit)))
	return &PaginatedArticles{
		Items:      items,
		Total:      total,
		Page:       q.Page,
		Limit:      q.Limit,
		TotalPages: totalPages,
	}, nil
}

// GetByID returns a single article by ID.
func (s *Service) GetByID(id uint) (*Article, error) {
	art, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("article not found")
		}
		return nil, err
	}
	return art, nil
}

// Create validates and creates a new article in draft status.
func (s *Service) Create(authorID uint, req CreateArticleRequest) (*Article, error) {
	catExists, err := s.repo.CategoryExists(req.CategoryID)
	if err != nil {
		return nil, err
	}
	if !catExists {
		return nil, errors.New("category not found")
	}

	generatedSlug, err := s.uniqueSlug(req.Title, 0)
	if err != nil {
		return nil, err
	}

	art := &Article{
		Title:      req.Title,
		Slug:       generatedSlug,
		Content:    req.Content,
		Thumbnail:  req.Thumbnail,
		CategoryID: req.CategoryID,
		AuthorID:   authorID,
		Status:     StatusDraft,
	}

	if err := s.repo.Create(art); err != nil {
		return nil, err
	}
	return s.repo.FindByID(art.ID)
}

// Publish sets an article status to published and records the current timestamp.
func (s *Service) Publish(id uint) (*Article, error) {
	art, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	art.Status = StatusPublished
	art.PublishedAt = &now

	if err := s.repo.Update(art); err != nil {
		return nil, err
	}
	return s.repo.FindByID(art.ID)
}

// Unpublish reverts an article status back to draft and clears published_at.
func (s *Service) Unpublish(id uint) (*Article, error) {
	art, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	art.Status = StatusDraft
	art.PublishedAt = nil

	if err := s.repo.Update(art); err != nil {
		return nil, err
	}
	return s.repo.FindByID(art.ID)
}

// Schedule sets an article status to scheduled for a future publication time.
func (s *Service) Schedule(id uint, publishedAt time.Time) (*Article, error) {
	if !publishedAt.After(time.Now()) {
		return nil, errors.New("published_at must be in the future")
	}

	art, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	art.Status = StatusScheduled
	art.PublishedAt = &publishedAt

	if err := s.repo.Update(art); err != nil {
		return nil, err
	}
	return s.repo.FindByID(art.ID)
}

// Update validates and updates an existing article.
func (s *Service) Update(id uint, req UpdateArticleRequest) (*Article, error) {
	art, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	catExists, err := s.repo.CategoryExists(req.CategoryID)
	if err != nil {
		return nil, err
	}
	if !catExists {
		return nil, errors.New("category not found")
	}

	generatedSlug, err := s.uniqueSlug(req.Title, id)
	if err != nil {
		return nil, err
	}

	art.Title = req.Title
	art.Slug = generatedSlug
	art.Content = req.Content
	art.Thumbnail = req.Thumbnail
	art.CategoryID = req.CategoryID

	if err := s.repo.Update(art); err != nil {
		return nil, err
	}
	return s.repo.FindByID(art.ID)
}

// Delete removes an article by ID.
func (s *Service) Delete(id uint) error {
	if _, err := s.GetByID(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}

// UploadThumbnail uploads a thumbnail image to Supabase Storage and updates the article.
func (s *Service) UploadThumbnail(id uint, data []byte, ext, contentType string) (*Article, error) {
	art, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	objectPath := fmt.Sprintf("articles/%d-%d%s", id, time.Now().Unix(), ext)
	publicURL, err := s.storage.Upload(data, objectPath, contentType)
	if err != nil {
		return nil, err
	}

	if art.Thumbnail != "" {
		_ = s.storage.Delete(art.Thumbnail)
	}

	art.Thumbnail = publicURL
	if err := s.repo.Update(art); err != nil {
		return nil, err
	}
	return s.repo.FindByID(art.ID)
}

// DeleteThumbnail removes the article's thumbnail from Supabase Storage and clears the URL.
func (s *Service) DeleteThumbnail(id uint) (*Article, error) {
	art, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	if art.Thumbnail != "" {
		_ = s.storage.Delete(art.Thumbnail)
		art.Thumbnail = ""
		if err := s.repo.Update(art); err != nil {
			return nil, err
		}
	}
	return s.repo.FindByID(art.ID)
}

func (s *Service) uniqueSlug(title string, excludeID uint) (string, error) {
	base := slug.Generate(title)
	exists, err := s.repo.SlugExists(base, excludeID)
	if err != nil {
		return "", err
	}
	if !exists {
		return base, nil
	}
	return fmt.Sprintf("%s-%d", base, time.Now().Unix()), nil
}

// GetPublicAll returns paginated published articles for public visitors.
func (s *Service) GetPublicAll(q ListArticleQuery) (*PaginatedArticles, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.Limit < 1 || q.Limit > 100 {
		q.Limit = 10
	}

	items, total, err := s.repo.FindPublicAll(q)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(q.Limit)))
	return &PaginatedArticles{
		Items:      items,
		Total:      total,
		Page:       q.Page,
		Limit:      q.Limit,
		TotalPages: totalPages,
	}, nil
}

// GetPublicBySlug returns a published article by slug, records a view, and returns related articles.
func (s *Service) GetPublicBySlug(slug, ip, userAgent string) (*Article, []Article, error) {
	art, err := s.repo.FindPublicBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, errors.New("article not found")
		}
		return nil, nil, err
	}

	_ = s.repo.RecordView(art.ID, ip, userAgent)
	related, _ := s.repo.FindRelatedPublic(art.CategoryID, art.ID, 4)
	return art, related, nil
}

// GetPublicByCategorySlug returns paginated published articles for a category slug.
func (s *Service) GetPublicByCategorySlug(catSlug string, page, limit int) (*PaginatedArticles, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	items, total, err := s.repo.FindPublicByCategorySlug(catSlug, page, limit)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	return &PaginatedArticles{
		Items:      items,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

// GetLatestPublic returns the latest published articles.
func (s *Service) GetLatestPublic(limit int) ([]Article, error) {
	if limit < 1 || limit > 50 {
		limit = 5
	}
	return s.repo.FindLatestPublic(limit)
}

// GetPopularPublic returns the most viewed published articles.
func (s *Service) GetPopularPublic(limit int) ([]Article, error) {
	if limit < 1 || limit > 50 {
		limit = 5
	}
	return s.repo.FindPopularPublic(limit)
}
