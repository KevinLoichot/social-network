package ws

import (
	"encoding/json"
	"social-network/internal/domain"
	"log"

	"github.com/gorilla/websocket"
)

// WSMessage represents an incoming WebSocket message from the browser.
type WSMessage struct {
	Type       string `json:"type"`
	ReceiverID int64  `json:"receiverId"`
	GroupID    int64  `json:"groupId"`
	Content    string `json:"content"`
}

/*
Client represents a connected WebSocket user.
It holds the connection, a message queue, a reference to the hub, the user's ID,
its username, and services for persisting and routing messages.
*/
type Client struct {
	conn                *websocket.Conn
	send                chan []byte
	hub                 *Hub
	userID              int64
	username            string
	messageService      domain.MessageService
	followService       domain.FollowService
	groupService        domain.GroupService
	groupMessageService domain.GroupMessageService
}

/*
readPump listens for incoming messages from the browser.
It runs in a goroutine and breaks on error (disconnection, timeout).
On exit, it unregisters the client from the hub and closes the connection.
*/
func (c *Client) readPump() {
	defer func() {
		if r := recover(); r != nil {
			log.Println("readPump: recovered from panic:", r)
		}
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			log.Println("readPump error :", err)
			break
		}

		var wsMsg WSMessage
		if err := json.Unmarshal(message, &wsMsg); err != nil {
			log.Println("readPump: invalid JSON:", err)
			continue
		}

		switch wsMsg.Type {
		case "message":
			// Follow-gate: at least one party must follow the other (accepted).
			aFollowsB, _ := c.followService.IsFollowing(c.userID, wsMsg.ReceiverID)
			bFollowsA, _ := c.followService.IsFollowing(wsMsg.ReceiverID, c.userID)
			if !aFollowsB && !bFollowsA {
				log.Printf("readPump: message blocked (no follow relationship) sender=%d receiver=%d", c.userID, wsMsg.ReceiverID)
				continue
			}

			saved, err := c.messageService.Send(c.userID, wsMsg.ReceiverID, wsMsg.Content)
			if err != nil {
				log.Println("readPump: send error:", err)
				continue
			}

			payload, err := json.Marshal(saved)
			if err != nil {
				log.Println("readPump: marshal error:", err)
				continue
			}

			c.hub.SendTo(wsMsg.ReceiverID, payload)
			c.send <- payload

		case "group_message":
			saved, err := c.groupMessageService.Send(wsMsg.GroupID, c.userID, wsMsg.Content)
			if err != nil {
				log.Println("readPump: group_message send error:", err)
				continue
			}

			payload, err := json.Marshal(saved)
			if err != nil {
				log.Println("readPump: group_message marshal error:", err)
				continue
			}

			members, err := c.groupService.GetMembers(wsMsg.GroupID)
			if err != nil {
				log.Println("readPump: group_message GetMembers error:", err)
				continue
			}
			for _, m := range members {
				if m.Status == "accepted" {
					c.hub.SendTo(m.UserID, payload)
				}
			}
		}
	}
}

/*
writePump listens on the send channel and forwards messages to the browser.
It returns on write error, closing the connection via defer.
*/
func (c *Client) writePump() {
	defer func() {
		if r := recover(); r != nil {
			log.Println("writePump: recovered from panic:", r)
		}
		c.conn.Close()
	}()

	for {
		select {
		case msg := <-c.send:
			err := c.conn.WriteMessage(websocket.TextMessage, msg)
			if err != nil {
				log.Println("writePump error :", err)
				return
			}
		}
	}
}
