package store

import (
	"bufio"
	"context"
	"filestore/constant"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"io"
	"log"
	"os"
	"strings"
)

var client *s3.Client

func init() {
	var credentialsProvider aws.CredentialsProvider
	credentialsProvider = credentials.StaticCredentialsProvider{
		Value: aws.Credentials{
			AccessKeyID:     constant.AccessKey,
			SecretAccessKey: constant.SecretKey,
			SessionToken:    "",
		},
	}
	cfg := aws.Config{
		// 必须指定地区，
		Region:       "us-east-1",
		Credentials:  credentialsProvider,
		BaseEndpoint: &constant.Endpoint,
	}

	// 创建S3客户端
	//client = s3.NewFromConfig(cfg)
	client = s3.NewFromConfig(cfg, func(options *s3.Options) {
		options.UsePathStyle = true
	})
}

func CreateBucket(bktName string) {
	bktInput := &s3.CreateBucketInput{
		Bucket: &bktName,
	}

	_, err := client.CreateBucket(context.TODO(), bktInput)
	if err != nil {
		panic(err)
	}
}

// UploadFile 上传文件到S3
func UploadFile(bucket string, key string, filePath string) {
	// 打开本地文件
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Println("upload file err=", err)
	}
	defer file.Close()
	// 上传文件到S3 bucket
	_, err = client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: &bucket,
		Key:    &key,
		Body:   file,
		ACL:    types.ObjectCannedACLPublicRead, // 设置为只读权限
	})
	if err != nil {
		fmt.Println("upload file err=", err)
		return
	}
	fmt.Printf("upload file success, bucket=%v, name=%v\n", bucket, key)
}

// DownloadFile 下载S3文件到本地
func DownloadFile(bucket string, key string, filePath string) {
	// 下载文件内容
	resp, err := client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: &bucket,
		Key:    &key,
	})
	if err != nil {
		fmt.Println("download file err=", err)
		return
	}
	defer resp.Body.Close()

	// 创建文件夹
	index := strings.LastIndex(filePath, "/")
	dir := filePath[:index]
	err = os.MkdirAll(dir, os.ModePerm)
	if err != nil {
		fmt.Println("download file err=", err)
	}
	// 写入文件
	file, err := os.Create(filePath)
	if err != nil {
		fmt.Println("download file err=", err)
		return
	}
	defer file.Close()

	buffer := make([]byte, 1024*2)
	for {
		reader := bufio.NewReader(resp.Body)
		n, err := reader.Read(buffer)
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal("download file err=", err)
			return
		}
		file.Write(buffer[:n])
	}
	fmt.Println("download file success, filePath=", filePath)
}
