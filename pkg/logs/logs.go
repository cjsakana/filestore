package logs

import (
	"filestore/pkg/util"
	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/sirupsen/logrus"
	"os"
	"time"
)

func init() {
	v := util.NewViper("conf", "config")
	dir := v.GetString("dir.logs")

	os.Mkdir(dir, 0755)

	logFile := dir + "/log.log"

	/* 日志轮转相关函数
	   WithMaxAge 和 WithRotationCount二者只能设置一个
	   `WithMaxAge` 设置文件清理前的最长保存时间
	   `WithRotationCount` 设置文件清理前最多保存的个数
	*/
	writer, _ := rotatelogs.New(
		logFile+".%Y%m%d",
		rotatelogs.WithLinkName(logFile),           //生成软链，指向最新日志文件
		rotatelogs.WithRotationTime(24*time.Hour),  //最小为1分钟轮询。默认60s  低于1分钟就按1分钟来
		rotatelogs.WithRotationCount(100),          //设置3份 大于3份 或到了清理时间 开始清理
		rotatelogs.WithRotationSize(100*1024*1024), //设置100MB大小,当大于这个容量时，创建新的日志文件
	)

	logrus.SetOutput(writer)
}
