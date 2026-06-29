package util

import (
	"crypto/sha256"
	"fmt"
	"github.com/sirupsen/logrus"
	"io"
	"os"
)

// Sha256 对密码进行sha256加密
func Sha256(phone, pwd string) string {
	h := sha256.New()
	h.Write([]byte(phone + pwd))
	return fmt.Sprintf("%x", h.Sum(nil))
}

// Sha256File 对文件进行sha256加密
func Sha256File(dst string) string {
	f, err := os.Open(dst)

	if err != nil {
		logrus.Errorln("open file failed, err:", err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		logrus.Errorln("encode file failed, err:", err)
	}

	return fmt.Sprintf("%x", h.Sum(nil))
}
