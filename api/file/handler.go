package file

import (
	"encoding/json"
	"filestore/internal/model"
	"filestore/internal/mq"
	"filestore/internal/service"
	"filestore/pkg/response"
	"filestore/pkg/util"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func UploadFile(c *gin.Context) {
	u, _ := c.Get("user")
	user := u.(model.User)
	file, err := c.FormFile("file")

	if err != nil {
		response.Res(c, http.StatusInternalServerError, nil, "上传失败", 0)
		return
	}

	v := util.NewViper("conf", "config")
	dir := v.GetString("dir.tmpFile")
	dst := fmt.Sprintf("%s/%s", dir, file.Filename)

	// 上传文件到指定的目录
	err = c.SaveUploadedFile(file, dst)
	if err != nil {
		response.Res(c, http.StatusInternalServerError, nil, "上传失败", 0)
		return
	}

	userFile, ok := service.Upload(dst, file, user.ID)
	if !ok {
		response.Res(c, http.StatusInternalServerError, nil, "上传失败", 0)
		return
	}
	////
	fileSha256 := util.Sha256File(dst)
	transferData := mq.TransferData{
		FileHash:     fileSha256,
		CurLocation:  dst,
		DestLocation: fileSha256,
	}
	pubData, _ := json.Marshal(transferData)

	// 重发3次，成功就不发了
	for i := 0; i < 3; i++ {
		ok = mq.Publish(pubData)
		if ok {
			break
		}
	}
	////
	data := map[string]interface{}{"user_file": userFile}
	response.Res(c, http.StatusOK, data, "上传成功", 0)
}

func TryFastUpload(c *gin.Context) {
	u, _ := c.Get("user")
	user := u.(model.User)

	fileHash := c.PostForm("file_hash")
	fileName := c.PostForm("file_name")

	_, ok := service.GetFile(fileHash)
	if !ok {
		response.Res(c, http.StatusInternalServerError, nil, "无法使用秒传", 0)
		return
	}

	// 由于这个网盘是没有设计目录的，所以得保证文件唯一
	_, ok = service.GetUserFilesByFileHash(fileHash, user.ID)
	if ok {
		response.Res(c, http.StatusInternalServerError, nil, "文件已存在", 0)
		return
	}

	// fileHash存在就直接秒传，就是直接把信息写入用户文件表
	uf := model.UserFile{
		UserId:   user.ID,
		FileName: fileName,
		FileHash: fileHash,
	}
	ok = service.CreateUserFile(&uf)
	if ok {
		data := map[string]interface{}{"user_file": uf}
		response.Res(c, http.StatusOK, data, "触发秒传，上传成功", 0)
		return
	}
	response.Res(c, http.StatusInternalServerError, nil, "秒传失败", 0)
	return

}

func Download(c *gin.Context) {
	u, _ := c.Get("user")
	user := u.(model.User)
	fileHash := c.Param("file_hash")
	file, ok := service.GetFile(fileHash)
	if !ok {
		response.Res(c, http.StatusInternalServerError, nil, "获取下载链接失败", 0)
		return
	}

	userFile, ok := service.GetUserFilesByFileHash(fileHash, user.ID)
	if !ok {
		response.Res(c, http.StatusInternalServerError, nil, "获取下载链接失败", 0)
		return
	}
	data := map[string]interface{}{
		"url":       file.Location,
		"file_name": userFile.FileName,
	}
	response.Res(c, http.StatusOK, data, "获取下载链接成功", 0)
	return
}

func UpdateFileName(c *gin.Context) {
	u, _ := c.Get("user")
	user := u.(model.User)

	fileHash := c.PostForm("file_hash")
	fileName := c.PostForm("file_name")
	file, ok := service.GetUserFilesByFileHash(fileHash, user.ID)
	fmt.Println(fileName)
	fmt.Println(fileHash)
	if !ok {
		response.Res(c, http.StatusInternalServerError, nil, "网络错误", 0)
		return
	}
	if fileName == "" {
		response.Res(c, http.StatusInternalServerError, nil, "文件名不能为空", 0)
		return
	}
	file.FileName = fileName
	ok = service.UpdateUserFile(file)
	if !ok {
		response.Res(c, http.StatusInternalServerError, nil, "更新失败", 0)
		return
	}
	response.Res(c, http.StatusOK, nil, "更新成功", 0)
	return

}

func DeleteFile(c *gin.Context) {
	id := c.Param("id")
	UFId, _ := strconv.Atoi(id)
	ok := service.DeleteUserFile(UFId)
	if ok {
		response.Res(c, http.StatusOK, nil, "删除成功", 0)
		return
	} else {
		response.Res(c, http.StatusInternalServerError, nil, "删除失败", 0)
		return
	}
}

func GetUserFiles(c *gin.Context) {
	u, _ := c.Get("user")
	user := u.(model.User)
	userFiles, ok := service.FindUserFiles(user.ID)
	if ok {
		data := map[string]interface{}{"user_files": userFiles}
		response.Res(c, http.StatusOK, data, "获取用户文件成功", 0)
		return
	} else {
		response.Res(c, http.StatusInternalServerError, nil, "获取用户文件失败", 0)
		return
	}
}
