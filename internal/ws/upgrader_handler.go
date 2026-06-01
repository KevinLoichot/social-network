package ws

import (
	"social-network/internal/domain"
	"net/http"

	"github.com/gorilla/websocket"
)

// upgrader upgrades an HTTP connection to a WebSocket connection.
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

/*
ServeWS authenticates the user via session cookie, upgrades the HTTP request
to a WebSocket connection, creates a Client with all required services,
registers it in the hub, and starts its read/write goroutines.
*/
func ServeWS(
	hub *Hub,
	authService domain.AuthService,
	messageService domain.MessageService,
	followService domain.FollowService,
	groupService domain.GroupService,
	groupMessageService domain.GroupMessageService,
	w http.ResponseWriter,
	r *http.Request,
) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := authService.GetUserByToken(cookie.Value)
	if err != nil || user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &Client{
		conn:                conn,
		send:                make(chan []byte, 256),
		hub:                 hub,
		userID:              user.ID,
		username:            user.Username,
		messageService:      messageService,
		followService:       followService,
		groupService:        groupService,
		groupMessageService: groupMessageService,
	}
	hub.register <- client

	go client.writePump()
	go client.readPump()
}
