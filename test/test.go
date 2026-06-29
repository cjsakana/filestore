package main

import (
	"filestore/internal/service"
	"fmt"
)

func main() {
	//repository.GetMySQLConn().AutoMigrate(model.User{})
	//repository.GetMySQLConn().AutoMigrate(model.File{}, model.UserFile{})
	ok := service.GetUserByPhone("12345678900")
	fmt.Println(ok)
	ok = service.CreateUser("a", "12345678900", "123456")
	fmt.Println(ok)

}
