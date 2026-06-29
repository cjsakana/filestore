package response

import (
	"github.com/gin-gonic/gin"
)

func Res(c *gin.Context, code int, data interface{}, msg string, httpCode int) {
	if httpCode == 0 {
		httpCode = 200
	}
	c.JSON(httpCode, gin.H{
		"code": code,
		"data": data,
		"msg":  msg,
	})
}
