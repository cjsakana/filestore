package user

import (
	"filestore/internal/model"
	"filestore/internal/service"
	"filestore/pkg/middleware"
	"filestore/pkg/response"
	"filestore/pkg/util"
	"github.com/gin-gonic/gin"
	"net/http"
)

func Signup(c *gin.Context) {
	username := c.PostForm("username")
	phone := c.PostForm("phone")
	pwd := c.PostForm("password")
	code := c.PostForm("code")

	// TODO 验证码
	_ = code

	// 手机号唯一，判断是否能获取到用户
	ok := service.GetUserByPhone(phone)
	if ok {
		response.Res(c, http.StatusInternalServerError, nil, "注册失败，手机号已被注册", 0)
		return
	}

	ok = service.CreateUser(username, phone, pwd)
	if ok {
		response.Res(c, http.StatusOK, nil, "注册成功", 0)
	} else {
		response.Res(c, http.StatusInternalServerError, nil, "注册失败，请重试", 0)

	}
}

func DeleteAccount(c *gin.Context) {
	u, _ := c.Get("user")
	user := u.(model.User)
	ok := service.DeleteUser(int(user.ID))
	if ok {
		response.Res(c, http.StatusOK, nil, "注销成功", 0)
	} else {
		response.Res(c, http.StatusInternalServerError, nil, "注销失败，请重试", 0)
	}
}

func Login(c *gin.Context) {
	phone := c.PostForm("phone")
	pwd := c.PostForm("password")
	pwdEnc := util.Sha256(phone, pwd)
	_, ok := service.GetUser(phone, pwdEnc)

	if !ok {
		response.Res(c, http.StatusInternalServerError, nil, "登录失败，请重试", 0)
		return
	}
	token := middleware.MakeUserToken(phone, pwd)
	if token == "" {
		response.Res(c, http.StatusInternalServerError, nil, "登录失败，请重试", 0)
		return
	}

	data := map[string]string{"token": token}
	response.Res(c, http.StatusOK, data, "登录成功", 0)
}

func Logout(c *gin.Context) {
	//u, _ := c.Get("user")
	//user := u.(model.User)
	// TODO 其他操作

	ok := true
	if ok {
		response.Res(c, http.StatusOK, nil, "退出成功", 0)
	} else {
		response.Res(c, http.StatusInternalServerError, nil, "退出失败，请重试", 0)
	}
}

func UpdateUser(c *gin.Context) {
	u, _ := c.Get("user")
	user := u.(model.User)

	user.Name = c.PostForm("username")
	password := c.PostForm("password")

	if password != "" {
		user.PwdEnc = util.Sha256(password, password)
	}

	ok := service.UpdateUser(&user)
	if ok {
		response.Res(c, http.StatusOK, nil, "修改成功", 0)
	} else {
		response.Res(c, http.StatusInternalServerError, nil, "修改失败，请重试", 0)
	}
}
