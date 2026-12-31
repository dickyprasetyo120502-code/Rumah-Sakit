package article

import (
	"time"

	"hospital-news-api/internal/category"
	"hospital-news-api/internal/tag"
	"hospital-news-api/internal/user"
)

// ArticleStatus defines allowed publishing states for an article.
type ArticleStatus string

const (
	StatusDraft     ArticleStatus = "draft"
	StatusPublished ArticleStatus = "published"
	StatusScheduled ArticleStatus = "scheduled"
)

// Article represents a hospital news article or announcement.
type Article struct {
	ID          uint              `gorm:"primaryKey" json:"id"`
	Title       string            `gorm:"type:varchar(255);not null" json:"title"`
	Slug        string            `gorm:"type:varchar(280);uniqueIndex;not null" json:"slug"`
	Content     string            `gorm:"type:text;not null" json:"content"`
	Thumbnail   string            `gorm:"type:varchar(500)" json:"thumbnail"`
	CategoryID  uint              `gorm:"not null;index" json:"category_id"`
	Category    category.Category `gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"category,omitempty"`
	AuthorID    uint              `gorm:"not null;index" json:"author_id"`
	Author      user.User         `gorm:"foreignKey:AuthorID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"author,omitempty"`
	Status      ArticleStatus     `gorm:"type:varchar(20);default:'draft';not null;index" json:"status"`
	PublishedAt *time.Time        `gorm:"index" json:"published_at"`
	Tags        []tag.Tag         `gorm:"many2many:article_tags;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"tags,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// ArticleView records individual views of an article for analytics.
type ArticleView struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ArticleID uint      `gorm:"not null;index" json:"article_id"`
	Article   Article   `gorm:"foreignKey:ArticleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	IPAddress string    `gorm:"type:varchar(45)" json:"ip_address"`
	UserAgent string    `gorm:"type:text" json:"user_agent"`
	ViewedAt  time.Time `gorm:"autoCreateTime;index" json:"viewed_at"`
}
