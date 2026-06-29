package main

import (
	"encoding/json"
	"filestore/internal/mq"
	"filestore/internal/service"
	"filestore/internal/store"
	"filestore/pkg/util"
	"github.com/sirupsen/logrus"
	"os"
)

// ProcessTransfer : 处理文件转移
func ProcessTransfer(msg []byte) bool {

	// 1.解析msg
	pubData := mq.TransferData{}
	err := json.Unmarshal(msg, &pubData)
	if err != nil {
		logrus.Info(err.Error())
		return false
	}

	// 2.打开临时存储的文件，获取文件句柄
	// 3. 将内容读出来上传到cos
	destLoc := store.CosUploadFile(pubData.FileHash, pubData.CurLocation)
	if destLoc == "" {
		return false
	}
	// 4. 更新存储表
	file, ok := service.GetFile(pubData.FileHash)

	if !ok {
		return false
	}
	file.Location = destLoc

	ok = service.UpdateFile(file)
	if !ok {
		return false
	}

	// 删除文件
	os.Remove(pubData.CurLocation)

	return true
}

func main() {
	v := util.NewViper("conf", "config")
	asyncTransferEnable := v.GetBool("rabbitmq.asyncTransferEnable")
	if !asyncTransferEnable {
		logrus.Info("异步转移文件功能目前被禁用，请检查相关配置")
		return
	}
	logrus.Info("文件转移服务启动中，开始监听转移任务队列...")
	mq.StartConsume(ProcessTransfer)
}
