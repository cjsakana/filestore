package middleware

import (
	"filestore/constant"
	"filestore/pkg/util"
	"github.com/dgrijalva/jwt-go"
	"time"
)

// 数据模板
type MyClaims struct {
	Phone    string
	Password string
	jwt.StandardClaims
}

func MakeUserToken(phone, pwd string) string {
	pwdEnc := util.Sha256(phone, pwd)
	claims := MyClaims{
		phone,
		pwdEnc,
		jwt.StandardClaims{
			ExpiresAt: time.Now().Unix() + constant.ExpiresAt,
			Issuer:    constant.JWTIssuer,
			NotBefore: time.Now().Unix(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, _ := token.SignedString(constant.SigningKey)
	return ss
}

func ParserToken(tokenString string) (*jwt.Token, error) {
	token, err := jwt.ParseWithClaims(tokenString, &MyClaims{},
		func(token *jwt.Token) (interface{}, error) {
			//返回一个秘钥
			return constant.SigningKey, nil
		})
	//claims, ok := token.Claims.(*MyClaims)：断言类型，看解析完的token对不对
	//token.Valid：判断token是否有效，是否过期了

	return token, err
}
