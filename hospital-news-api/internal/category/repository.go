package category

import "gorm.io/gorm"

// Repository handles database operations for categories.
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new category Repository.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// FindAll returns all categories ordered by name ascending.
func (r *Repository) FindAll() ([]Category, error) {
	var categories []Category
	if err := r.db.Order("name ASC").Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

// FindByID returns a category by its ID.
func (r *Repository) FindByID(id uint) (*Category, error) {
	var cat Category
	if err := r.db.First(&cat, id).Error; err != nil {
		return nil, err
	}
	return &cat, nil
}

// ExistsByNameOrSlug checks if another category already uses the given name or slug.
func (r *Repository) ExistsByNameOrSlug(name, slug string, excludeID uint) (bool, error) {
	var count int64
	query := r.db.Model(&Category{}).Where("(LOWER(name) = LOWER(?) OR slug = ?)", name, slug)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// CountArticlesByCategoryID counts articles referencing a category.
func (r *Repository) CountArticlesByCategoryID(categoryID uint) (int64, error) {
	var count int64
	if err := r.db.Table("articles").Where("category_id = ?", categoryID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// Create inserts a new category.
func (r *Repository) Create(cat *Category) error {
	return r.db.Create(cat).Error
}

// Update saves changes to an existing category.
func (r *Repository) Update(cat *Category) error {
	return r.db.Save(cat).Error
}

// Delete removes a category by ID.
func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&Category{}, id).Error
}
