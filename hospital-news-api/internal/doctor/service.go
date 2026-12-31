package doctor

import (
	"errors"

	"hospital-news-api/internal/poli"

	"gorm.io/gorm"
)

// Service implements business logic for doctors.
type Service struct {
	repo *Repository
}

// NewService creates a new doctor Service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetAll returns doctors filtered by poliID and active status.
func (s *Service) GetAll(poliID uint, onlyActive bool) ([]Doctor, error) {
	return s.repo.FindAll(poliID, onlyActive)
}

// GetByID returns a single doctor by ID.
func (s *Service) GetByID(id uint) (*Doctor, error) {
	d, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("doctor not found")
		}
		return nil, err
	}
	return d, nil
}

// GetPublicByPoliSlug returns an active poli and its active doctors.
func (s *Service) GetPublicByPoliSlug(slug string) (*poli.Poli, []Doctor, error) {
	p, docs, err := s.repo.FindPublicByPoliSlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, errors.New("poli not found")
		}
		return nil, nil, err
	}
	return p, docs, nil
}

// Create validates and creates a new doctor.
func (s *Service) Create(req CreateDoctorRequest) (*Doctor, error) {
	exists, err := s.repo.PoliExists(req.PoliID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("poli not found")
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	gender := req.Gender
	if gender == "" {
		gender = "male"
	}

	photo := req.Photo
	if photo == "" {
		photo = defaultDoctorAvatar(gender)
	}

	d := &Doctor{
		Name:           req.Name,
		Gender:         gender,
		Specialization: req.Specialization,
		Photo:          photo,
		PoliID:         req.PoliID,
		Schedule:       req.Schedule,
		Bio:            req.Bio,
		IsActive:       isActive,
	}
	if err := s.repo.Create(d); err != nil {
		return nil, err
	}
	return s.repo.FindByID(d.ID)
}

// Update validates and updates an existing doctor.
func (s *Service) Update(id uint, req UpdateDoctorRequest) (*Doctor, error) {
	d, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	exists, err := s.repo.PoliExists(req.PoliID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("poli not found")
	}

	gender := req.Gender
	if gender == "" {
		gender = d.Gender
	}
	if gender == "" {
		gender = "male"
	}

	photo := req.Photo
	if photo == "" {
		photo = defaultDoctorAvatar(gender)
	}

	d.Name = req.Name
	d.Gender = gender
	d.Specialization = req.Specialization
	d.Photo = photo
	d.PoliID = req.PoliID
	d.Schedule = req.Schedule
	d.Bio = req.Bio
	if req.IsActive != nil {
		d.IsActive = *req.IsActive
	}

	if err := s.repo.Update(d); err != nil {
		return nil, err
	}
	return s.repo.FindByID(d.ID)
}

// Delete removes a doctor by ID.
func (s *Service) Delete(id uint) error {
	if _, err := s.GetByID(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}

func defaultDoctorAvatar(gender string) string {
	if gender == "female" {
		return "default-doctor-female"
	}
	return "default-doctor-male"
}
