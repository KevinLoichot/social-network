package ws

import "encoding/json"

// directMsg holds a targeted message destined for a specific user.
type directMsg struct {
	receiverID int64
	payload    []byte
}

// presenceUser is a compact representation of an online user for presence events.
type presenceUser struct {
	UserID   int64  `json:"userId"`
	Username string `json:"username"`
}

/*
presenceEvent is the WebSocket event sent to clients on connect or disconnect.
Type can be "user_online", "user_offline", or "user_list".
*/
type presenceEvent struct {
	Type  string         `json:"type"`
	User  *presenceUser  `json:"user,omitempty"`
	Users []presenceUser `json:"users,omitempty"`
}

/*
Hub is the central manager for all WebSocket clients.
It handles registration, unregistration, message broadcasting,
and direct routing to a specific client by user ID.
*/
type Hub struct {
	clients    map[int64]*Client // userID -> connected client
	register   chan *Client      // channel to register a new client
	unregister chan *Client      // channel to unregister a disconnected client
	broadcast  chan []byte       // channel to send a message to all clients
	direct     chan directMsg    // channel to send a message to a specific client
}

// NewHub creates and returns an initialized Hub with all channels ready to use.
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[int64]*Client),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan []byte),
		direct:     make(chan directMsg, 256),
	}
}

/*
Run starts the Hub event loop.
It listens on register, unregister, broadcast and direct channels
and updates the client map accordingly.
*/
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client.userID] = client
			users := make([]presenceUser, 0, len(h.clients))
			for _, c := range h.clients {
				users = append(users, presenceUser{UserID: c.userID, Username: c.username})
			}
			if listPayload, err := json.Marshal(presenceEvent{Type: "user_list", Users: users}); err == nil {
				client.send <- listPayload
			}
			if onlinePayload, err := json.Marshal(presenceEvent{Type: "user_online", User: &presenceUser{UserID: client.userID, Username: client.username}}); err == nil {
				for id, c := range h.clients {
					if id != client.userID {
						c.send <- onlinePayload
					}
				}
			}

		case client := <-h.unregister:
			if _, ok := h.clients[client.userID]; ok {
				delete(h.clients, client.userID)
				close(client.send)
				if offlinePayload, err := json.Marshal(presenceEvent{Type: "user_offline", User: &presenceUser{UserID: client.userID, Username: client.username}}); err == nil {
					for _, c := range h.clients {
						c.send <- offlinePayload
					}
				}
			}

		case message := <-h.broadcast:
			for _, client := range h.clients {
				client.send <- message
			}

		case dm := <-h.direct:
			if client, ok := h.clients[dm.receiverID]; ok {
				client.send <- dm.payload
			}
		}
	}
}

// SendTo routes a message payload to the client identified by receiverID.
func (h *Hub) SendTo(receiverID int64, msg []byte) {
	h.direct <- directMsg{receiverID: receiverID, payload: msg}
}
