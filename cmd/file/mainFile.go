package main

import (
	"filestore/api/file"
	"filestore/pkg/util"
	"fmt"
)

func main() {
	v := util.NewViper("conf", "config")
	port := v.GetString("server.file.port")

	// 9091
	p := fmt.Sprintf(":%s", port)

	r := file.FileRouter()
	r.Run(p)
}
