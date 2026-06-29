package util

import (
	"fmt"
	"github.com/spf13/viper"
)

func NewViper(path, name string) *viper.Viper {
	v := viper.New()
	v.SetConfigName(name) // 文件名
	v.AddConfigPath(path) // 文件路径
	err := v.ReadInConfig()
	if err != nil {
		fmt.Printf("read %s/%s err:%s\n", path, name, err)
		return nil
	}
	return v
}
