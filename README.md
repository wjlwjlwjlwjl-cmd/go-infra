> go-infra 是一个面向后端服务开发的基础能力库，基于 Go 语言封装常用中间件、工具组件和基础设施接入逻辑。项目目标是将数据库、消息队列、对象存储、缓存、鉴权、服务发现、容器管理和 WebSocket 等通用能力统一抽象，减少业务代码中的重复初始化和底层调用。
>
> 当前模块包括：
>
> - Postgres：数据库连接与 GORM 接入
> - RabbitMQ：交换机、队列、绑定、发布与消费
> - OSS：对象存储客户端及预签名上传、下载
> - Redis：连接管理与常用数据结构操作
> - Random ID：基于 `crypto/rand` 生成随机 ID
> - JWT：Token 生成、解析与用户身份信息提取
> - Docker SDK：镜像、容器、命令执行和生命周期管理
> - Nacos：服务注册、注销、发现与实例订阅
> - Serializer：统一序列化与反序列化
> - WebSocket：连接接收、消息读取和服务端推送

# 一、Postgres

> [gorm](https://gorm.io/zh_CN/)
> gorm 无法生成全文索引列，需要自己手动配置一下生成的sql，手动导入

- postgres 连接类
- tools/migrate-gen 中放了建表 SQL 工具
- 数据库容器建立时，自动建立表结构、zhparser 扩展和分词配置

# 二、RabbitMQ

> [amqp091-go](https://github.com/rabbitmq/amqp091-go)

- rabbitmq 连接
- 创建交换机
- 创建消息队列
- 绑定交换机（routing key）
- 发布消息
- 消费消息（go 这里的做法不是回调函数，而是返回一个 chan，可以通过 range 不断获得新的消息处理）

# 三、OSS

> [Aliyun Go SDK V2](https://www.alibabacloud.com/help/zh/oss/developer-reference/manual-for-go-sdk-v2/?spm=a2c63.p38356.help-menu-31815.d_1_1_4.ccec5486u6mPss)

* 初始化客户端
* 预签名上传（客户端自行调用 PUT）
* 预签名下载（客户端自行调用 GET）

# 四、Redis

> [go-redis](https://github.com/redis/go-redis)

* 连接初始化与 ping 通路检测
* Key、String、List、Set、Hash、ZSet 常用操作封装

# 五、Random Id

> 使用标准库，crypto/rand，UUID V4

* 产生 12 位或者 16 位的随机 ID
* 摘自库中注释：Read fills b with cryptographically secure random bytes. It never returns an error, and always fills b entirely.

# 六、JWT

> [golang-jwt v5](https://github.com/golang-jwt/jwt)

- 创建 JWT，Claim 目前为了适配 B、C 端以及维持用户态的需求，存放了 UserId、Role
- 从 JWT 中解析 UserId、Role

# 七、Docker Go SDK

> [github.com/moby/moby/client](https://link.wtturl.cn/?target=https%3A%2F%2Fdocs.docker.com%2Fengine%2Fapi%2Fsdk%2F&scene=im&aid=497858&lang=zh)

* docker 服务器连接，走环境变量，会读取 `DOCKER_HOST`，否则回退到 `unix:///var/run/docker.sock`
* 拉取镜像
* 获取镜像列表
* 判断容器存在性、运行容器、获取容器名称、获取容器 id
* 执行命令（docker exec），stdin、stdout 的重定向与退出码收集
* 容器的停止与清理

# 八、Nacos 2.4.3

## 8.1 中间件定位

* 服务发现
* 服务注册
* 配置中心（目前还没有外接数据库，和网关 Higress 对接起来有些麻烦，而且上层使用上没有区别，后期再考虑完成这件事；并且 Nacos 定位目前就是“升级版的 Etcd 手搓网关”，配置中心不是主要设计，相对优先级放低）
* ~~外接 `Postgres` 数据库`docker compose -f docker-compose-mid.yml up -d postgres`，先启动数据库接下来导入外接数据库 schema，例如 `PGPASSWORD=123 cat ./postgres/pg-schema.sql | docker exec -i postgres-server psql -U diinkikot -d nacos`接下来启动全部中间件即可，其中 Nacos 启动较慢~~
* 节点权重配置、同地域优先等
* 管理前端：`http://127.0.0.1:8848/nacos`，默认管理员账号与密码：初次登陆手动确认管理员账号、密码

## 8.2 接口封装

1. 初始化，创建 Nacos 客户端
2. 注册当前实例
3. 优雅注销实例，否则依赖 Nacos 的心跳超时剔除
4. 全量拉取健康实例快照，初始化本地缓存（接口保留）
5. 订阅，更新本地缓存（接口保留）
6. 取消订阅（接口保留）
7. ~~关闭 Nacos 客户端~~ 当前使用的 nacos-sdk-go 没有提供相关接口，进程退出后心跳、轮询协程等会自动退出
8. 使用姿势：

   服务端注册

   ```go
   func main(){
       nacosClient := nacos.NacosClient{}
       nacosClient.Init("test_namespace", 10000, "nacos", "nacos", "warn", "172.18.0.1", 8848)
       nacosClient.RegisterInstance(ip, port, serviceName, weight, ephemeral) // 后台会有 goroutine 负责心跳保活

       defer func() {
           // 主动下线实例，不调用这个方法只能通过 Nacos 心跳机制下线，会有延时
           nacosClient.DeregisterInstance(ip, port, serviceName, ephemeral)
       }()
   }
   ```

   客户端发现

   ```go
   func main(){
       nacosClient := &NacosClient{}
       nacosClient.Init("test_namespace", 10000, "nacos", "nacos", "warn", "172.18.0.1", 8848)
       nacosClient.GetInstances("test_service1") // 会根据注册时的权重，随机选择一个可用节点
   }
   ```

# 九、序列化、反序列化

> go 标准库的 Marshal、Unmarshal 方法已经提供了序列化、反序列化的方法，这里只是包装起来

# 十、WebSocket

> [Gorilla WebSocket](https://pkg.go.dev/github.com/gorilla/websocket#section-readme)

封装的功能面向服务端推送，如下两个

* 接收客户端连接
* 服务端主动推送消息

另外值得注意的一点，`Gorilla WebSocket` 的连接断开判断通过 `ReadMessage` 的异常返回值判断，没有 `websocket++（Cpp  WebSocket 框架）` 的那种 `OnClose` 回调函数

# 十二、密码的带盐存储与校验

> [bcrypt](https://pkg.go.dev/golang.org/x/crypto@v0.60.0/bcrypt)

* go 的标准库中有提供相应方法，但是需要自己解析字段，所以采用 go 官方扩展库的方法
* 明文密码 + 随机盐 -> 带盐密码（加密）存储
* 带盐密码 -> 盐 + 待核对密码进行校验

# 十三、邮件发送

> [gomail](https://pkg.go.dev/gopkg.in/gomail.v2@v2.0.0-20160411212932-81ebce5c23df)

* 主要对接发送邮件验证码的接口
* 走 smtp，账号、密码从环境变量读取

# 十四、YAML 配置文件加载

> [yaml.v3](https://pkg.go.dev/gopkg.in/yaml.v3@v3.0.1)

* 使用 yaml.Unmarshal 进行反序列化到指定结构体

# 十五、通用 B、C 端用户管理

## 15.1 B 端用户管理

1. 获取用户总数、拉黑用户总数
2. 分页获取用户列表
3. 管理员登录
4. 拉黑用户
5. 创建其他用户

## 15.2 C 端用户管理

1. 发送邮箱验证码
2. 创建用户
3. 昵称登录
4. 邮箱登陆
5. 获取用户信息
6. 设置用户学校、专业、签名、头像（待和文件服务对齐）
7. **TODO**，通过昵称搜索用户（全文索引）

# 十六、通用文件服务

1. 获取预签名上传
2. 获取预签名下载

# 十七、网关

1. 从 nacos 获取实例，负载均衡的发起请求
2. 反向代理转发请求（目前使用 HTTP 方式）

# 十八、日志配置

1. 彩色打印，时间、打印位置、日志级别，在服务启动前调用 `logger.HandleLogger` 即可