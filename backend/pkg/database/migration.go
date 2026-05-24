package database

import (
	"fmt"

	"blogflow/internal/model/entity"

	"gorm.io/gorm"
)

func ContentModels() []interface{} {
	return []interface{}{
		&entity.Category{},
		&entity.Post{},
		&entity.PostTag{},
		&entity.PostParagraph{},
	}
}

func AuthModels() []interface{} {
	return []interface{}{
		&entity.User{},
	}
}

func AutoMigrateContent(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("db is required")
	}

	return db.AutoMigrate(ContentModels()...)
}

func AutoMigrateAuth(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("db is required")
	}

	return db.AutoMigrate(AuthModels()...)
}
