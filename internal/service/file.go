package service

import (
	"filestore/internal/model"
	"filestore/internal/repository"
	"filestore/pkg/util"
	"gorm.io/gorm"
	"mime/multipart"
)

var _ *gorm.DB = repository.GetMySQLConn() // 留着以后用

func UpdateFile(file *model.File) bool {
	affected := db.Updates(&file).RowsAffected
	if affected != 0 {
		return true
	} else {
		return false
	}
}

func GetFile(filename string) (*model.File, bool) {
	file := &model.File{}
	affected := db.Where("file_name = ?", filename).First(file).RowsAffected
	if affected != 0 {
		return file, true
	} else {
		return nil, false
	}
}

func Upload(dst string, file *multipart.FileHeader, userId uint) (*model.UserFile, bool) {
	fileHash := util.Sha256File(dst)

	fileMeta := model.File{
		FileName: fileHash,
		FileSize: file.Size,
		Location: dst,
	}
	userFile := model.UserFile{
		UserId:   userId,
		FileName: file.Filename,
		FileHash: fileHash,
	}

	tx := db.Begin()
	err := tx.Create(&fileMeta).Error
	if err != nil {
		tx.Rollback()
		return nil, false
	}
	err = tx.Create(&userFile).Error
	if err != nil {
		tx.Rollback()
		return nil, false

	}
	tx.Commit()
	return &userFile, true
}
