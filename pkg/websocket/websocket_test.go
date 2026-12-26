package websocket

import (
	"fmt"
	"testing"
	"time"

	"go-infra/pkg/constants"
	"go-infra/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func TestWebSocketManager_HandleWSConnection(t *testing.T) {
	jwt_token, err := jwt.NewToken("1234567890", constants.ADMIN)
	if err != nil {
		t.Fatalf("Failed to create JWT token: %v", err)
	}
	fmt.Println(jwt_token)

	r := gin.Default()
	manager := WebSocketManager{}
	manager.Init()

	r.GET("/ws", func(c *gin.Context) {
		manager.HandleWSConnection(c.Writer, c.Request)
	})

	fmt.Println("WebSocket server is running on port 8001")

	// 开启一个 goroutine，测试服务端推送逻辑
	go func() {
		fmt.Println("10 秒后开始推送消息")
		time.Sleep(10 * time.Second)
		for i := 0; i < 10; i++ {
			time.Sleep(1 * time.Second)
			manager.SendMessageToUser("1234567890", []byte("Hello, client!"))
		}
	}()

	r.Run(":8001")
}
