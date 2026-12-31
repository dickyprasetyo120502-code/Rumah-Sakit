package doctor

import (
	"hospital-news-api/internal/poli"

	"gorm.io/gorm"
)

// Repository handles database operations for doctors.
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new doctor Repository.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// FindAll returns doctors, optionally filtered by poliID and active status.
func (r *Repository) FindAll(poliID uint, onlyActive bool) ([]Doctor, error) {
	var doctors []Doctor
	q := r.db.Preload("Poli").Order("name ASC")
	if onlyActive {
		q = q.Where("is_active = ?", true)
	}
	if poliID > 0 {
		q = q.Where("poli_id = ?", poliID)
	}
	if err := q.Find(&doctors).Error; err != nil {
		return nil, err
	}
	return doctors, nil
}

// FindByID returns a doctor by ID with Poli preloaded.
func (r *Repository) FindByID(id uint) (*Doctor, error) {
	var d Doctor
	if err := r.db.Preload("Poli").First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

// FindPublicByPoliSlug returns an active poli and its active doctors.
func (r *Repository) FindPublicByPoliSlug(slug string) (*poli.Poli, []Doctor, error) {
	var p poli.Poli
	if err := r.db.Where("slug = ? AND is_active = ?", slug, true).First(&p).Error; err != nil {
		return nil, nil, err
	}

	var doctors []Doctor
	if err := r.db.Where("poli_id = ? AND is_active = ?", p.ID, true).Order("name ASC").Find(&doctors).Error; err != nil {
		return nil, nil, err
	}
	return &p, doctors, nil
}

// PoliExists checks whether a poli with the given ID exists.
func (r *Repository) PoliExists(poliID uint) (bool, error) {
	var count int64
	if err := r.db.Table("polis").Where("id = ?", poliID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// Create inserts a new doctor.
func (r *Repository) Create(d *Doctor) error {
	return r.db.Create(d).Error
}

// Update saves changes to an existing doctor.
func (r *Repository) Update(d *Doctor) error {
	return r.db.Save(d).Error
}

// Delete removes a doctor by ID.
func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&Doctor{}, id).Error
}
