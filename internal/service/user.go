package service

import (
	"filestore/internal/model"
	"filestore/internal/repository"
	"filestore/pkg/util"
)

var db = repository.GetMySQLConn()

func CreateUser(name, phone, pwd string) bool {
	pwdEnc := util.Sha256(phone, pwd) //加密

	err := db.Create(&model.User{
		Name:   name,
		Phone:  phone,
		PwdEnc: pwdEnc,
	}).Error

	if err != nil {
		return false
	}
	return true
}

func DeleteUser(id int) bool {
	affected := db.Delete(&model.User{}, id).RowsAffected
	if affected != 0 {
		return true
	} else {
		return false
	}
}

func UpdateUser(user *model.User) bool {
	affected := db.Updates(&user).RowsAffected
	if affected != 0 {
		return true
	} else {
		return false
	}
}

func GetUser(phone, pwdEnc string) (*model.User, bool) {
	user := &model.User{}
	affected := db.Where("phone = ? and pwd_enc = ?", phone, pwdEnc).First(user).RowsAffected
	if affected != 0 {
		return user, true
	} else {
		return nil, false
	}
}

// GetUserByPhone 判断存不存在该用户，手机号唯一
func GetUserByPhone(phone string) bool {
	user := &model.User{}
	affected := db.Where("phone = ?", phone).First(user).RowsAffected
	if affected != 0 {
		return true
	} else {
		return false
	}
}
