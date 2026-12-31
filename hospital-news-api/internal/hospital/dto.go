package hospital

// UpdateProfileRequest represents the payload to update the hospital profile.
type UpdateProfileRequest struct {
	Name           string `json:"name" binding:"required,min=2,max=200"`
	Tagline        string `json:"tagline"`
	Vision         string `json:"vision"`
	Mission        string `json:"mission"`
	History        string `json:"history"`
	Address        string `json:"address"`
	Phone          string `json:"phone"`
	EmergencyPhone string `json:"emergency_phone"`
	Email          string `json:"email"`
	OperatingHours string `json:"operating_hours"`
	InstagramURL   string `json:"instagram_url"`
	FacebookURL    string `json:"facebook_url"`
	YoutubeURL     string `json:"youtube_url"`
}

// CreateContactRequest represents the payload for a visitor contact message.
type CreateContactRequest struct {
	Name    string `json:"name" binding:"required,min=2,max=120"`
	Email   string `json:"email" binding:"required,email"`
	Phone   string `json:"phone"`
	Subject string `json:"subject" binding:"required,min=3,max=200"`
	Message string `json:"message" binding:"required,min=5"`
}

// FacilityRequest represents the payload to create or update a facility.
type FacilityRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=150"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	IsActive    *bool  `json:"is_active"`
}
