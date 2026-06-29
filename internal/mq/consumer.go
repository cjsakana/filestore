package mq

import (
	"github.com/sirupsen/logrus"
)

var done chan bool

// StartConsume : 接收消息
func StartConsume(callback func(msg []byte) bool) {
	msgs, err := channel.Consume(
		transOSSQueueName, // 队列名
		"",                // 消费者标签
		true,              //自动应答
		false,             // 非唯一的消费者
		false,             // rabbitMQ只能设置为false
		false,             // noWait, false表示会阻塞直到有消息过来
		nil)
	if err != nil {
		logrus.Info(err.Error())

		return
	}

	done = make(chan bool)

	go func() {
		// 循环读取channel的数据
		for mgs := range msgs {
			ok := callback(mgs.Body)
			if !ok {
				// TODO: 将任务写入错误队列，待后续处理
			}
		}
	}()

	// 接收done的信号, 没有信息过来则会一直阻塞，避免该函数退出
	<-done

	// 关闭通道
	channel.Close()
}

// StopConsume : 停止监听队列
func StopConsume() {
	done <- true
}
