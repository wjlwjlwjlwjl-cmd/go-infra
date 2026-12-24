package rabbitmq

import (
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

// amqp://用户名:密码@主机:端口/虚拟主机
var conn_template string = "amqp://%s:%s@%s:%d"

// ExchangeType 交换机类型
type ExchangeType string

const (
	ExchangeTypeDirect  ExchangeType = "direct"
	ExchangeTypeTopic   ExchangeType = "topic"
	ExchangeTypeFanout  ExchangeType = "fanout"
	ExchangeTypeHeaders ExchangeType = "headers"
)

type RabbitMQClient struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
}

// Init 初始化RabbitMQ连接
// @param host RabbitMQ主机
// @param user RabbitMQ用户名
// @param password RabbitMQ密码
// @param port RabbitMQ端口
// @return error 错误信息
func (r *RabbitMQClient) Init(
	host string,
	user string,
	password string,
	port uint,
) error {
	conn_str := fmt.Sprintf(conn_template, user, password, host, port)

	var err error
	r.Conn, err = amqp.Dial(conn_str)
	if err != nil {
		log.Fatalf("amqp dial fail %s: %v", conn_str, err)
	}

	r.Channel, err = r.Conn.Channel()
	if err != nil {
		log.Fatalf("amqp channel fail %s: %v", conn_str, err)
	}
	return err
}

// Close 关闭RabbitMQ连接
func (r *RabbitMQClient) Close() {
	if r.Channel != nil {
		r.Channel.Close()
	}
	if r.Conn != nil {
		r.Conn.Close()
	}
}

func (r *RabbitMQClient) DeclareExchange(
	exchange string,
	exchange_type ExchangeType,
) error {
	err := r.Channel.ExchangeDeclare(
		exchange,
		string(exchange_type),
		true,
		false,
		false,
		false,
		nil,
	)
	return err
}

// DeclareQueue 声明队列，建议参数：true，false，false，false
// @param queue_name 队列名称
// @return amqp.Queue 队列信息
// @return error 错误信息
func (r *RabbitMQClient) DeclareQueue(
	exchange_name string,
	queue_name string,
) (amqp.Queue, error) {
	// 声明队列
	queue, err := r.Channel.QueueDeclare(
		queue_name,
		true,
		false,
		false,
		false,
		amqp.Table{},
	)
	return queue, err
}

// BindQueue 绑定队列到交换机
// @param exchange_name 交换机名称
// @param queue_name 队列名称
// @param routing_key 路由键
// @return error 错误信息
func (r *RabbitMQClient) BindQueue(
	exchange_name string,
	queue_name string,
	routing_key string,
) error {
	err := r.Channel.QueueBind(
		queue_name,
		routing_key,
		exchange_name,
		false,
		nil,
	)
	return err
}

// Publish 发布消息
// @param exchange 交换机名称
// @param routing_key 路由键
// @param body 消息体
// @return error 错误信息
func (r *RabbitMQClient) Publish(
	exchange string,
	routing_key string,
	body []byte,
) error {
	err := r.Channel.Publish(
		exchange,
		routing_key,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	return err
}

// Consume 消费消息
// @param queue_name 队列名称
// @return <-chan amqp.Delivery 消息通道，可以一直从 chan 获取新的数据处理
// @return error 错误信息
func (r *RabbitMQClient) Consume(
	queue_name string,
) (<-chan amqp.Delivery, error) {
	msgs, err := r.Channel.Consume(
		queue_name,
		"",    // 自动生成
		false, //手动应答
		false,
		false,
		false,
		nil,
	)
	return msgs, err
}
