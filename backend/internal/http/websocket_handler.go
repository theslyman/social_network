package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"social-network/backend/internal/db"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// --- Definitions ---

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Allow all origins for dev; restrict in prod
	CheckOrigin: func(r *http.Request) bool { return true },
}

// --- Hub ---

type Hub struct {
	// Registered clients: map[UserID] -> map[*Client]bool (allows multiple devices per user)
	clients map[string]map[*Client]bool

	// Inbound messages from the clients.
	broadcast chan WsMessage

	// Register requests from the clients.
	register chan *Client

	// Unregister requests from clients.
	unregister chan *Client

	// Dependencies to save messages to DB
	MessageStore      *db.MessageStore
	GroupMessageStore *db.GroupMessageStore
	GroupMemberStore  *db.GroupMemberStore
}

func NewHub(msgStore *db.MessageStore, groupMsgStore *db.GroupMessageStore, groupMemStore *db.GroupMemberStore) *Hub {
	return &Hub{
		broadcast:         make(chan WsMessage),
		register:          make(chan *Client),
		unregister:        make(chan *Client),
		clients:           make(map[string]map[*Client]bool),
		MessageStore:      msgStore,
		GroupMessageStore: groupMsgStore,
		GroupMemberStore:  groupMemStore,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			if h.clients[client.userID] == nil {
				h.clients[client.userID] = make(map[*Client]bool)
			}
			h.clients[client.userID][client] = true

		case client := <-h.unregister:
			if _, ok := h.clients[client.userID]; ok {
				if _, ok := h.clients[client.userID][client]; ok {
					delete(h.clients[client.userID], client)
					close(client.send)
					if len(h.clients[client.userID]) == 0 {
						delete(h.clients, client.userID)
					}
				}
			}

		case message := <-h.broadcast:
			h.handleMessage(message)
		}
	}
}

// handleMessage routes messages to specific users or groups
func (h *Hub) handleMessage(msg WsMessage) {
	// 1. Save to DB
	// 2. Broadcast to online users

	if msg.Type == "private" {
		// Send to Receiver
		h.sendToUser(msg.ReceiverID, msg)
		// Send back to Sender (so it appears in their UI too)
		h.sendToUser(msg.SenderID, msg)

	} else if msg.Type == "group" {
		// Fetch all members of the group
		// In a real app, optimize this cache
		// ctx := context.Background() 
		// members, _ := h.GroupMemberStore.GetMembers(ctx, msg.GroupID)
		
		// For demo, we assume we have a list of userIDs
		// for _, member := range members {
		// 	h.sendToUser(member.UserID, msg)
		// }
	}
}

func (h *Hub) sendToUser(userID string, msg WsMessage) {
	if clients, ok := h.clients[userID]; ok {
		for client := range clients {
			select {
			case client.send <- msg:
			default:
				close(client.send)
				delete(h.clients[userID], client)
			}
		}
	}
}

// --- Client ---

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan WsMessage
	userID string
}

type WsMessage struct {
	Type       string          `json:"type"` // "private" or "group"
	SenderID   string          `json:"sender_id"`
	ReceiverID string          `json:"receiver_id,omitempty"` // for private
	GroupID    string          `json:"group_id,omitempty"`    // for group
	Content    string          `json:"content"`
	Timestamp  time.Time       `json:"timestamp"`
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error { c.conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })
	for {
		var msg WsMessage
		err := c.conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}
		
		// Enforce SenderID integrity
		msg.SenderID = c.userID
		msg.Timestamp = time.Now()

		c.hub.broadcast <- msg
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteJSON(message); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// --- Handler ---

type WebSocketHandler struct {
	Hub      *Hub
	Sessions *db.SessionStore
}

func NewWebSocketHandler(hub *Hub, sessions *db.SessionStore) *WebSocketHandler {
	return &WebSocketHandler{
		Hub:      hub,
		Sessions: sessions,
	}
}

func (h *WebSocketHandler) ServeWs(w http.ResponseWriter, r *http.Request) {
	// 1. Authenticate via Cookie
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	
	session, err := h.Sessions.FindByID(r.Context(), cookie.Value)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Upgrade connection
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	// 3. Register Client
	client := &Client{hub: h.Hub, conn: conn, send: make(chan WsMessage, 256), userID: session.UserID}
	client.hub.register <- client

	// 4. Start Pumps
	go client.writePump()
	go client.readPump()
}