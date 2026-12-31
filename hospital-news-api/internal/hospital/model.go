package hospital

import "time"

// HospitalProfile stores the hospital's general profile information.
type HospitalProfile struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Name           string    `gorm:"type:varchar(200);not null" json:"name"`
	Tagline        string    `gorm:"type:varchar(255)" json:"tagline"`
	Vision         string    `gorm:"type:text" json:"vision"`
	Mission        string    `gorm:"type:text" json:"mission"`
	History        string    `gorm:"type:text" json:"history"`
	Address        string    `gorm:"type:text" json:"address"`
	Phone          string    `gorm:"type:varchar(50)" json:"phone"`
	EmergencyPhone string    `gorm:"type:varchar(50)" json:"emergency_phone"`
	Email          string    `gorm:"type:varchar(150)" json:"email"`
	OperatingHours string    `gorm:"type:varchar(150)" json:"operating_hours"`
	InstagramURL   string    `gorm:"type:varchar(255)" json:"instagram_url"`
	FacebookURL    string    `gorm:"type:varchar(255)" json:"facebook_url"`
	YoutubeURL     string    `gorm:"type:varchar(255)" json:"youtube_url"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ContactMessage stores inquiries submitted by website visitors.
type ContactMessage struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"type:varchar(120);not null" json:"name"`
	Email     string    `gorm:"type:varchar(150);not null" json:"email"`
	Phone     string    `gorm:"type:varchar(50)" json:"phone"`
	Subject   string    `gorm:"type:varchar(200);not null" json:"subject"`
	Message   string    `gorm:"type:text;not null" json:"message"`
	IsRead    bool      `gorm:"default:false;not null" json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

// Facility represents a hospital facility or service unit.
type Facility struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(150);not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	ImageURL    string    `gorm:"type:varchar(500)" json:"image_url"`
	IsActive    bool      `gorm:"default:true;not null" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
