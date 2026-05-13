package models

import (
	"time"

	"gorm.io/gorm"
)

type Book struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Author    *string   `json:"author"`
	Title     *string   `json:"title"`
	Publisher *string   `json:"publisher"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt
}

func MigrateBooks(db *gorm.DB) error {
	err := db.AutoMigrate(
		&Book{},
	)

	return err

}
