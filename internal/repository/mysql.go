package repository

import (
	"filestore/pkg/util"
	"fmt"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func GetMySQLConn() *gorm.DB {
	v := util.NewViper("conf", "config")

	database := v.Sub("database")
	mysqlMaster := database.Sub("mysql-master")

	username := mysqlMaster.GetString("username")
	password := mysqlMaster.GetString("password")
	host := mysqlMaster.GetString("host")

	port := mysqlMaster.GetString("port")
	dbName := mysqlMaster.GetString("dbName")
	timeout := mysqlMaster.GetString("timeout")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&timeout=%s",
		username, password, host, port, dbName, timeout)

	//连接Mysql，获取DB类型实例，用于后面的数据库读写操作
	db, err := gorm.Open(mysql.Open(dsn))
	if err != nil {
		logrus.Errorf("连接数据库失败，err=" + err.Error())
	}
	return db
}
