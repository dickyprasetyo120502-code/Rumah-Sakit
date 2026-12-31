package hospital

import "gorm.io/gorm"

// Repository handles database operations for hospital profile, contacts, and facilities.
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new hospital Repository.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// GetProfile returns the first hospital profile record.
func (r *Repository) GetProfile() (*HospitalProfile, error) {
	var p HospitalProfile
	if err := r.db.First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// SaveProfile creates or updates the hospital profile.
func (r *Repository) SaveProfile(p *HospitalProfile) error {
	return r.db.Save(p).Error
}

// CreateContact inserts a new contact message.
func (r *Repository) CreateContact(m *ContactMessage) error {
	return r.db.Create(m).Error
}

// FindAllContacts returns all contact messages ordered by newest first.
func (r *Repository) FindAllContacts() ([]ContactMessage, error) {
	var list []ContactMessage
	if err := r.db.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// MarkContactRead marks a contact message as read.
func (r *Repository) MarkContactRead(id uint) error {
	return r.db.Model(&ContactMessage{}).Where("id = ?", id).Update("is_read", true).Error
}

// DeleteContact removes a contact message by ID.
func (r *Repository) DeleteContact(id uint) error {
	return r.db.Delete(&ContactMessage{}, id).Error
}

// FindAllFacilities returns facilities ordered by name.
func (r *Repository) FindAllFacilities(onlyActive bool) ([]Facility, error) {
	var list []Facility
	q := r.db.Order("name ASC")
	if onlyActive {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// FindFacilityByID returns a facility by ID.
func (r *Repository) FindFacilityByID(id uint) (*Facility, error) {
	var f Facility
	if err := r.db.First(&f, id).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

// CreateFacility inserts a new facility.
func (r *Repository) CreateFacility(f *Facility) error {
	return r.db.Create(f).Error
}

// UpdateFacility saves changes to an existing facility.
func (r *Repository) UpdateFacility(f *Facility) error {
	return r.db.Save(f).Error
}

// DeleteFacility removes a facility by ID.
func (r *Repository) DeleteFacility(id uint) error {
	return r.db.Delete(&Facility{}, id).Error
}
