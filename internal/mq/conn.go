package mq

import (
	"filestore/pkg/util"
	"github.com/sirupsen/logrus"
	"github.com/streadway/amqp"
)

var channel *amqp.Channel
var rabbitmqURL string
var asyncTransferEnable bool
var transExchangeName string
var transOSSQueueName string

// 如果异常关闭，会接收通知
var notifyClose chan *amqp.Error

func init() {
	v := util.NewViper("conf", "config")
	asyncTransferEnable = v.GetBool("rabbitmq.asyncTransferEnable")
	rabbitmqURL = v.GetString("rabbitmq.rabbitURL")
	transExchangeName = v.GetString("rabbitmq.transExchangeName")
	transOSSQueueName = v.GetString("rabbitmq.transOSSQueueName")

	// 是否开启异步转移功能，开启时才初始化rabbitMQ连接
	if !asyncTransferEnable {
		return
	}
	if !initChannel() {
		channel.NotifyClose(notifyClose)
	}
	// 断线自动重连
	go func() {
		for {
			select {
			case msg := <-notifyClose:
				channel = nil
				logrus.Info("onNotifyChannelClosed: ", msg)
				initChannel()
			}
		}
	}()
}

func initChannel() bool {
	//判断通道创建了没有
	if channel != nil {
		return true
	}
	// 没有创建则连接rabbitmq
	conn, err := amqp.Dial(rabbitmqURL)
	if err != nil {
		logrus.Info(err.Error())
		return false
	}

	// 创建一个通道，发生和接收信息
	channel, err = conn.Channel()
	if err != nil {
		logrus.Info(err.Error())

		return false
	}
	err = channel.ExchangeDeclare(
		transExchangeName, // 交换机名称
		"fanout",          // 交换机类型
		true,              // 是否持久化
		false,             // 是否自动删除
		false,             // 是否内部使用
		false,             // 是否等待服务器响应
		nil,               // 其他属性
	)
	channel.QueueDeclare(
		transOSSQueueName, // 队列名字
		true,              // 是否持久化，
		false,             // 不用的时候是否自动删除
		false,             // 用来指定是否独占队列
		false,             // no-wait
		nil,               // 其他参数
	)
	channel.QueueBind(
		transOSSQueueName, // 队列名称
		"",                // 路由键，留空表示接收交换机的所有消息
		transExchangeName, // 交换机名称
		false,             // 是否等待服务器响应
		nil,               // 其他属性
	)
	return true
}
