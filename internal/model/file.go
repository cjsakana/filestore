package model

import (
	"gorm.io/gorm"
	"time"
)

type File struct {
	ID uint `gorm:"primarykey" json:"id"`

	FileName string `json:"filename" gorm:"unique"` // 文件名是sha256
	FileSize int64  `json:"file_size"`              // 文件大小
	Location string `json:"location"`               // 存储位置

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}
