package poli

import "gorm.io/gorm"

// Repository handles database operations for polis.
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new poli Repository.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// FindAll returns all polis ordered by name.
func (r *Repository) FindAll(onlyActive bool) ([]Poli, error) {
	var polis []Poli
	q := r.db.Order("name ASC")
	if onlyActive {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&polis).Error; err != nil {
		return nil, err
	}
	return polis, nil
}

// FindByID returns a poli by ID.
func (r *Repository) FindByID(id uint) (*Poli, error) {
	var p Poli
	if err := r.db.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// FindBySlug returns an active poli by slug.
func (r *Repository) FindBySlug(slug string) (*Poli, error) {
	var p Poli
	if err := r.db.Where("slug = ? AND is_active = ?", slug, true).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// ExistsByNameOrSlug checks if another poli already uses the name or slug.
func (r *Repository) ExistsByNameOrSlug(name, slug string, excludeID uint) (bool, error) {
	var count int64
	q := r.db.Model(&Poli{}).Where("(LOWER(name) = LOWER(?) OR slug = ?)", name, slug)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// CountDoctorsByPoliID counts doctors assigned to a poli.
func (r *Repository) CountDoctorsByPoliID(poliID uint) (int64, error) {
	var count int64
	if err := r.db.Table("doctors").Where("poli_id = ?", poliID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// Create inserts a new poli.
func (r *Repository) Create(p *Poli) error {
	return r.db.Create(p).Error
}

// Update saves changes to an existing poli.
func (r *Repository) Update(p *Poli) error {
	return r.db.Save(p).Error
}

// Delete removes a poli by ID.
func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&Poli{}, id).Error
}
