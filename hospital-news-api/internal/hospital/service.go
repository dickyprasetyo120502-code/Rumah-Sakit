package hospital

import (
	"errors"

	"gorm.io/gorm"
)

// Service implements business logic for hospital profile, contacts, and facilities.
type Service struct {
	repo *Repository
}

// NewService creates a new hospital Service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetProfile returns the hospital profile, or an empty default if not yet set.
func (s *Service) GetProfile() (*HospitalProfile, error) {
	p, err := s.repo.GetProfile()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &HospitalProfile{Name: "Rumah Sakit"}, nil
		}
		return nil, err
	}
	return p, nil
}

// UpdateProfile creates or updates the hospital profile.
func (s *Service) UpdateProfile(req UpdateProfileRequest) (*HospitalProfile, error) {
	p, err := s.repo.GetProfile()
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if p == nil {
		p = &HospitalProfile{}
	}

	p.Name = req.Name
	p.Tagline = req.Tagline
	p.Vision = req.Vision
	p.Mission = req.Mission
	p.History = req.History
	p.Address = req.Address
	p.Phone = req.Phone
	p.EmergencyPhone = req.EmergencyPhone
	p.Email = req.Email
	p.OperatingHours = req.OperatingHours
	p.InstagramURL = req.InstagramURL
	p.FacebookURL = req.FacebookURL
	p.YoutubeURL = req.YoutubeURL

	if err := s.repo.SaveProfile(p); err != nil {
		return nil, err
	}
	return p, nil
}

// SubmitContact saves a new visitor contact message.
func (s *Service) SubmitContact(req CreateContactRequest) (*ContactMessage, error) {
	m := &ContactMessage{
		Name:    req.Name,
		Email:   req.Email,
		Phone:   req.Phone,
		Subject: req.Subject,
		Message: req.Message,
	}
	if err := s.repo.CreateContact(m); err != nil {
		return nil, err
	}
	return m, nil
}

// GetAllContacts returns all contact messages.
func (s *Service) GetAllContacts() ([]ContactMessage, error) {
	return s.repo.FindAllContacts()
}

// MarkContactRead marks a contact message as read.
func (s *Service) MarkContactRead(id uint) error {
	return s.repo.MarkContactRead(id)
}

// DeleteContact deletes a contact message.
func (s *Service) DeleteContact(id uint) error {
	return s.repo.DeleteContact(id)
}

// GetAllFacilities returns facilities.
func (s *Service) GetAllFacilities(onlyActive bool) ([]Facility, error) {
	return s.repo.FindAllFacilities(onlyActive)
}

// CreateFacility creates a new facility.
func (s *Service) CreateFacility(req FacilityRequest) (*Facility, error) {
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	f := &Facility{
		Name:        req.Name,
		Description: req.Description,
		ImageURL:    req.ImageURL,
		IsActive:    isActive,
	}
	if err := s.repo.CreateFacility(f); err != nil {
		return nil, err
	}
	return f, nil
}

// UpdateFacility updates an existing facility.
func (s *Service) UpdateFacility(id uint, req FacilityRequest) (*Facility, error) {
	f, err := s.repo.FindFacilityByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("facility not found")
		}
		return nil, err
	}

	f.Name = req.Name
	f.Description = req.Description
	f.ImageURL = req.ImageURL
	if req.IsActive != nil {
		f.IsActive = *req.IsActive
	}
	if err := s.repo.UpdateFacility(f); err != nil {
		return nil, err
	}
	return f, nil
}

// DeleteFacility deletes a facility by ID.
func (s *Service) DeleteFacility(id uint) error {
	if _, err := s.repo.FindFacilityByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("facility not found")
		}
		return err
	}
	return s.repo.DeleteFacility(id)
}
