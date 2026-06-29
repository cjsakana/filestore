package model

import (
	"gorm.io/gorm"
	"time"
)

type UserFile struct {
	ID uint `gorm:"primarykey" json:"id"`

	UserId   uint   `json:"user_id"`                 // 上传用户
	FileName string `json:"file_name"`               // 文件名
	FileHash string `json:"file_hash" gorm:"unique"` // 文件hash值，关联file表

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}
