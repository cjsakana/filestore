package file

import (
	"filestore/pkg/auth"
	"filestore/pkg/middleware"
	"github.com/gin-gonic/gin"
)

func FileRouter() *gin.Engine {
	r := gin.New()
	r.Use(middleware.Cors())
	r.Use(auth.Auth)
	r.POST("/file", UploadFile)
	r.POST("/file/fast", TryFastUpload)
	r.GET("/file/:file_hash", Download)
	r.GET("/user_file", GetUserFiles)
	r.PUT("/file", UpdateFileName)
	r.DELETE("/file/:id", DeleteFile)

	return r
}
