package entity

import "time"

type Category struct {
	ID        uint   `gorm:"primaryKey"`
	Slug      string `gorm:"size:64;not null;uniqueIndex"`
	Label     string `gorm:"size:128;not null"`
	Desc      string `gorm:"type:text"`
	Posts     []Post `gorm:"foreignKey:CategorySlug;references:Slug"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Post struct {
	ID           string          `gorm:"size:64;primaryKey"`
	CategorySlug string          `gorm:"size:64;not null;index"`
	Category     Category        `gorm:"foreignKey:CategorySlug;references:Slug"`
	Title        string          `gorm:"size:255;not null"`
	Author       string          `gorm:"size:128;not null"`
	PublishedAt  *time.Time      `gorm:"index"`
	Excerpt      string          `gorm:"type:text"`
	Cover        string          `gorm:"size:64"`
	Status       string          `gorm:"size:32;not null;default:published;index"`
	Tags         []PostTag       `gorm:"foreignKey:PostID;references:ID"`
	Paragraphs   []PostParagraph `gorm:"foreignKey:PostID;references:ID"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type PostTag struct {
	ID        uint   `gorm:"primaryKey"`
	PostID    string `gorm:"size:64;not null;uniqueIndex:idx_post_tag_name"`
	Name      string `gorm:"size:64;not null;uniqueIndex:idx_post_tag_name"`
	Position  int    `gorm:"not null;default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type PostParagraph struct {
	ID        uint   `gorm:"primaryKey"`
	PostID    string `gorm:"size:64;not null;index"`
	Body      string `gorm:"type:text;not null"`
	Position  int    `gorm:"not null;default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
