package main

import (
	"filestore/api/user"
	"filestore/pkg/util"
	"fmt"
)

func main() {
	v := util.NewViper("conf", "config")
	port := v.GetString("server.user.port")

	//9090
	p := fmt.Sprintf(":%s", port)

	r := user.UserRouter()
	r.Run(p)
}
