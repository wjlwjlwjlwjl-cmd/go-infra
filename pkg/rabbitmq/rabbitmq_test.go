package rabbitmq

import (
	"testing"
)

func TestRabbitMQClient(t *testing.T) {
	// 初始化RabbitMQ客户端
	client := &RabbitMQClient{}
	defer client.Close()
	err := client.Init("127.0.0.1", "admin", "admin123", 5672)
	if err != nil {
		t.Fatal("rabbitmq init fail: ", err)
	}
	t.Logf("rabbitmq init success")

	// 测试声明交换机
	err = client.DeclareExchange("test_exchange", "direct")
	if err != nil {
		t.Fatalf("declare exchange fail: %v", err)
	}
	t.Logf("declare exchange success")

	// 测试声明队列
	_, err = client.DeclareQueue("test_exchange", "test_queue")
	if err != nil {
		t.Fatalf("declare queue fail: %v", err)
	}
	t.Logf("declare queue success")

	// 测试绑定队列
	err = client.BindQueue("test_exchange", "test_queue", "test_routing_key")
	if err != nil {
		t.Fatalf("bind queue fail: %v", err)
	}
	t.Logf("bind queue success")

	// 测试发布消息
	err = client.Publish("test_exchange", "test_routing_key", []byte("test message"))
	if err != nil {
		t.Fatalf("publish message fail: %v", err)
	}
	t.Logf("publish message success")

	// 测试消费消息
	msgs, err := client.Consume("test_queue")
	if err != nil {
		t.Fatalf("consume message fail: %v", err)
	}
	t.Logf("consume message success")

	// 打印消费的消息
	msg := <-msgs
	t.Logf("consume message: %s", string(msg.Body))

	// 确认消息
	err = msg.Ack(false)
	if err != nil {
		t.Fatalf("ack message fail: %v", err)
	}
	t.Logf("ack message success")
}
