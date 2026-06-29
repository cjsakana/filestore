package user

import (
	"filestore/pkg/auth"
	"filestore/pkg/middleware"
	"github.com/gin-gonic/gin"
)

func UserRouter() *gin.Engine {
	r := gin.New()
	r.Use(middleware.Cors())

	r.POST("/user", Signup)
	r.POST("/user/login", Login)
	r.Use(auth.Auth)
	r.GET("/user/logout", Logout)
	r.PUT("/user", UpdateUser)
	r.DELETE("/user", DeleteAccount)

	return r
}
