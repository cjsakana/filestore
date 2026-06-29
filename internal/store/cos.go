package store

import (
	"context"
	"filestore/constant"
	"fmt"
	"net/http"
	"net/url"

	"github.com/tencentyun/cos-go-sdk-v5"
)

// 通过 tag 的方式，用户可以将请求参数或者请求头部放进签名中。
type URLToken struct {
	SessionToken string `url:"x-cos-security-token,omitempty" header:"-"`
}

var (
	c *cos.Client
)

func init() {
	// 替换成您的临时密钥
	ak := constant.CosSecretID
	sk := constant.CosSecretKey

	endpoint := constant.Endpoint
	u, _ := url.Parse(endpoint)
	b := &cos.BaseURL{BucketURL: u}
	c = cos.NewClient(b, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  ak,
			SecretKey: sk,
		},
	})
}

func CosUploadFile(key string, filePath string) string {

	opt := &cos.MultiUploadOptions{
		ThreadPoolSize: 4,
		CheckPoint:     true,
	}

	res, _, err := c.Object.Upload(context.Background(), key, filePath, opt)
	if err != nil {
		fmt.Println(err.Error())
	}
	return res.Location
}
