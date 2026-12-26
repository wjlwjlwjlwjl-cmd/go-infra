package websocket

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"go-infra/pkg/jwt"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{}

type WebSocketManager struct {
	conn_manager map[string]*websocket.Conn // user_id，websocket 句柄
	rw_lock      sync.RWMutex
}

func (manager *WebSocketManager) Init() {
	manager.conn_manager = make(map[string]*websocket.Conn)
	manager.rw_lock = sync.RWMutex{}
}

// 接收一个 websocket 链接
func (manager *WebSocketManager) HandleWSConnection(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	user_id, err := jwt.GetUserIdFromJWT(token)
	if err != nil {
		log.Println("Failed to get user_id from JWT:", err)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Failed to upgrade to WebSocket:", err)
		return
	}
	defer conn.Close()

	manager.rw_lock.Lock()
	manager.conn_manager[user_id] = conn
	manager.rw_lock.Unlock()

	fmt.Println("Client connected:", user_id)

	for {
		_, _, err := conn.ReadMessage() // 客户端的正常下线、异常下线都在这里的错误中传出
		if err != nil {
			manager.rw_lock.Lock()
			delete(manager.conn_manager, user_id)
			manager.rw_lock.Unlock()

			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, 
				websocket.CloseNoStatusReceived, websocket.CloseAbnormalClosure) {
				log.Println("Client closed connection:", err)
			}  else {
				log.Println("Client msg read error:", err)
			}
			break
		}
	}
}

// 发送消息到指定用户
func (manager *WebSocketManager) SendMessageToUser(user_id string, message []byte) error {
	manager.rw_lock.RLock()
	defer manager.rw_lock.RUnlock()

	conn, ok := manager.conn_manager[user_id]
	if !ok {
		log.Println("User not found:", user_id)
		return fmt.Errorf("user's connection not found: %s", user_id)
	}

	err := conn.WriteMessage(websocket.TextMessage, message)
	if err != nil {
		log.Println("Failed to send message to user:", err)
		return fmt.Errorf("failed to send message to user: %s", user_id)
	}
	return nil
}
