package auth

import (
	"filestore/internal/service"
	"filestore/pkg/middleware"
	"filestore/pkg/response"
	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"net/http"
)

func Auth(c *gin.Context) {
	tokenString := c.GetHeader("Authorization")

	tokenString = tokenString[len("Bearer "):]
	token, err := middleware.ParserToken(tokenString)

	if err == nil {
		// token 验证通过，说明是带着 token 登录
		// 在这里进行带 token 登录的处理逻辑

		claims, _ := token.Claims.(*middleware.MyClaims)

		user, ok := service.GetUser(claims.Phone, claims.Password)

		if !ok {
			response.Res(c, http.StatusUnauthorized, nil, "token无效", 0)
			c.Abort()
			return
		} else {
			// 因为 user 是 *model.User 类型，所以需要 *user 来获取里面的值，而不是传指针
			// 假如 user 是 model.User 类型，则是 user
			c.Set("user", *user)
			c.Next()
			return
		}
	} else {
		ve, _ := err.(*jwt.ValidationError)
		if ve.Errors&jwt.ValidationErrorExpired != 0 {
			// token令牌已过期
			response.Res(c, http.StatusUnauthorized, nil, "token令牌已过期", 0)
			c.Abort()
			return
		}

		// 令牌格式不正确
		response.Res(c, http.StatusUnauthorized, nil, "token无效", 0)
		c.Abort()
		return
	}
}
