package poli

import (
	"errors"

	"hospital-news-api/pkg/slug"

	"gorm.io/gorm"
)

// Service implements business logic for polis.
type Service struct {
	repo *Repository
}

// NewService creates a new poli Service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetAll returns all polis (filtered by active status if onlyActive is true).
func (s *Service) GetAll(onlyActive bool) ([]Poli, error) {
	return s.repo.FindAll(onlyActive)
}

// GetByID returns a poli by ID.
func (s *Service) GetByID(id uint) (*Poli, error) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("poli not found")
		}
		return nil, err
	}
	return p, nil
}

// Create validates and creates a new poli.
func (s *Service) Create(req CreatePoliRequest) (*Poli, error) {
	generatedSlug := slug.Generate(req.Name)
	exists, err := s.repo.ExistsByNameOrSlug(req.Name, generatedSlug, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("poli name or slug already exists")
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	p := &Poli{
		Name:        req.Name,
		Slug:        generatedSlug,
		Description: req.Description,
		Icon:        req.Icon,
		IsActive:    isActive,
	}
	if err := s.repo.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

// Update validates and updates an existing poli.
func (s *Service) Update(id uint, req UpdatePoliRequest) (*Poli, error) {
	p, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	generatedSlug := slug.Generate(req.Name)
	exists, err := s.repo.ExistsByNameOrSlug(req.Name, generatedSlug, id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("poli name or slug already exists")
	}

	p.Name = req.Name
	p.Slug = generatedSlug
	p.Description = req.Description
	p.Icon = req.Icon
	if req.IsActive != nil {
		p.IsActive = *req.IsActive
	}

	if err := s.repo.Update(p); err != nil {
		return nil, err
	}
	return p, nil
}

// Delete removes a poli if no doctors are assigned to it.
func (s *Service) Delete(id uint) error {
	if _, err := s.GetByID(id); err != nil {
		return err
	}
	docCount, err := s.repo.CountDoctorsByPoliID(id)
	if err != nil {
		return err
	}
	if docCount > 0 {
		return errors.New("cannot delete poli that still has doctors")
	}
	return s.repo.Delete(id)
}
