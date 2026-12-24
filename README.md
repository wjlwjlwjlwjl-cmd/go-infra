# Postgres

> gorm

- postgres 连接类

# RabbitMQ

> amqp091-go

- rabbitmq 连接
- 创建交换机
- 创建消息队列
- 绑定交换机（routing key）
- 发布消息
- 消费消息（go 这里的做法不是回调函数，而是返回一个 chan，可以通过 range 不断获得新的消息处理）

# OSS

> Aliyun OSS Go SDK V2

* 初始化客户端
* 预签名上传（客户端自行调用 PUT）
* 预签名下载（客户端自行调用 GET）

# Redis

> go-redis

* 连接初始化与 ping 通路检测
* Key、String、List、Set、Hash、ZSet 常用操作封装

# Random Id

> 使用标准库，crypto/rand，UUID V4

* 产生 12 位或者 16 位的随机 ID
* 摘自库中注释：Read fills b with cryptographically secure random bytes. It never returns an error, and always fills b entirely.

# JWT

> golang-jwt v5

- 创建 JWT，Claim 目前为了适配 B、C 端以及维持用户态的需求，存放了 UserId、Role
- 从 JWT 中解析 UserId、Role
