package doctor

// CreateDoctorRequest represents the payload to create a doctor.
type CreateDoctorRequest struct {
	Name           string `json:"name" binding:"required,min=2,max=150"`
	Gender         string `json:"gender" binding:"omitempty,oneof=male female"`
	Specialization string `json:"specialization" binding:"required,min=2,max=150"`
	Photo          string `json:"photo"`
	PoliID         uint   `json:"poli_id" binding:"required"`
	Schedule       string `json:"schedule"`
	Bio            string `json:"bio"`
	IsActive       *bool  `json:"is_active"`
}

// UpdateDoctorRequest represents the payload to update a doctor.
type UpdateDoctorRequest struct {
	Name           string `json:"name" binding:"required,min=2,max=150"`
	Gender         string `json:"gender" binding:"omitempty,oneof=male female"`
	Specialization string `json:"specialization" binding:"required,min=2,max=150"`
	Photo          string `json:"photo"`
	PoliID         uint   `json:"poli_id" binding:"required"`
	Schedule       string `json:"schedule"`
	Bio            string `json:"bio"`
	IsActive       *bool  `json:"is_active"`
}
