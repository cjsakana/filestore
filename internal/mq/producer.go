package mq

import (
	"github.com/sirupsen/logrus"
	"github.com/streadway/amqp"
)

// Publish : 发布消息
func Publish(msg []byte) bool {
	// 1. 判断channel是否正常
	if !initChannel() {
		return false
	}
	// 2. 执行发布操作
	err := channel.Publish(
		transExchangeName, // 交换机
		transOSSQueueName, //队列名字
		false,             // 如果没有对应的queue, 就会丢弃这条消息
		false,             //
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        msg})
	if err != nil {
		logrus.Info(err.Error())
		return false
	}

	return true
}
