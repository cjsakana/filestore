package service

import (
	"filestore/internal/model"
	"filestore/internal/repository"
	"fmt"
)

var _ = repository.GetMySQLConn()

func CreateUserFile(userFIle *model.UserFile) bool {
	err := db.Create(userFIle).Error
	if err != nil {
		return false
	}
	return true
}

func DeleteUserFile(id int) bool {
	affected := db.Delete(&model.UserFile{}, id).RowsAffected
	if affected != 0 {
		return true
	} else {
		return false
	}
}

func UpdateUserFile(uf *model.UserFile) bool {
	affected := db.Updates(&uf).RowsAffected
	fmt.Println(affected)
	fmt.Println(uf)
	if affected != 0 {
		return true
	} else {
		return false
	}
}

func GetUserFilesByFileHash(fileHash string, userId uint) (*model.UserFile, bool) {
	uf := &model.UserFile{}
	affected := db.Where("file_hash = ? and user_id = ?", fileHash, userId).Find(uf).RowsAffected
	if affected != 0 {
		return uf, true
	} else {
		return nil, false
	}
}

func FindUserFiles(userId uint) (*[]model.UserFile, bool) {
	uf := &[]model.UserFile{}
	affected := db.Where("user_id = ?", userId).Find(uf).RowsAffected
	if affected != 0 {
		return uf, true
	} else {
		return nil, false
	}
}
