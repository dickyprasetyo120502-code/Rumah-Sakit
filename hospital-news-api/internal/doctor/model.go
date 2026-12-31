package doctor

import (
	"time"

	"hospital-news-api/internal/poli"
)

// Doctor represents a hospital doctor assigned to a polyclinic (Poli).
type Doctor struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Name           string    `gorm:"type:varchar(150);not null" json:"name"`
	Gender         string    `gorm:"type:varchar(10);default:'male';not null" json:"gender"`
	Specialization string    `gorm:"type:varchar(150);not null" json:"specialization"`
	Photo          string    `gorm:"type:varchar(500)" json:"photo"`
	PoliID         uint      `gorm:"not null;index" json:"poli_id"`
	Poli           poli.Poli `gorm:"foreignKey:PoliID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"poli,omitempty"`
	Schedule       string    `gorm:"type:varchar(255)" json:"schedule"`
	Bio            string    `gorm:"type:text" json:"bio"`
	IsActive       bool      `gorm:"default:true;not null" json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
