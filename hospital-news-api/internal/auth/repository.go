package auth

import (
	"hospital-news-api/internal/user"

	"gorm.io/gorm"
)

// Repository handles database queries for authentication.
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new auth Repository.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// FindUserByEmail finds an active user by email along with their Role.
func (r *Repository) FindUserByEmail(email string) (*user.User, error) {
	var u user.User
	if err := r.db.Preload("Role").Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// FindUserByID finds a user by ID along with their Role.
func (r *Repository) FindUserByID(id uint) (*user.User, error) {
	var u user.User
	if err := r.db.Preload("Role").First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}
