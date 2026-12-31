package category

import (
	"errors"

	"hospital-news-api/pkg/slug"

	"gorm.io/gorm"
)

// Service implements business logic for categories.
type Service struct {
	repo *Repository
}

// NewService creates a new category Service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetAll returns all categories.
func (s *Service) GetAll() ([]Category, error) {
	return s.repo.FindAll()
}

// GetByID returns a single category by ID.
func (s *Service) GetByID(id uint) (*Category, error) {
	cat, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}
	return cat, nil
}

// Create validates and creates a new category with an auto-generated slug.
func (s *Service) Create(req CreateCategoryRequest) (*Category, error) {
	generatedSlug := slug.Generate(req.Name)
	exists, err := s.repo.ExistsByNameOrSlug(req.Name, generatedSlug, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("category name or slug already exists")
	}

	cat := &Category{
		Name:        req.Name,
		Slug:        generatedSlug,
		Description: req.Description,
	}
	if err := s.repo.Create(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

// Update validates and updates an existing category.
func (s *Service) Update(id uint, req UpdateCategoryRequest) (*Category, error) {
	cat, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	generatedSlug := slug.Generate(req.Name)
	exists, err := s.repo.ExistsByNameOrSlug(req.Name, generatedSlug, id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("category name or slug already exists")
	}

	cat.Name = req.Name
	cat.Slug = generatedSlug
	cat.Description = req.Description

	if err := s.repo.Update(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

// Delete removes a category if no articles reference it.
func (s *Service) Delete(id uint) error {
	if _, err := s.GetByID(id); err != nil {
		return err
	}

	articleCount, err := s.repo.CountArticlesByCategoryID(id)
	if err != nil {
		return err
	}
	if articleCount > 0 {
		return errors.New("cannot delete category that is still used by articles")
	}

	return s.repo.Delete(id)
}
