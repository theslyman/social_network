package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"social-network/backend/internal/db"
	"social-network/backend/internal/handlers"
	"social-network/backend/internal/models"
)

// Client represents a websocket client
type Client struct {
	ID       string
	UserID   string
	Conn     *websocket.Conn
	Hub      *Hub
	Send     chan []byte
	ChatIDs  map[string]bool // Chats the client is connected to
}

// Hub maintains the set of active clients and broadcasts messages
type Hub struct {
	// Registered clients
	clients map[string]*Client

	// Register requests from clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Mutex for thread safety
	mu sync.Mutex

	// Database stores for persisting messages
	messageStore      *db.MessageStore
	groupMessageStore *db.GroupMessageStore
}

// Message represents a chat message
type Message struct {
	Type      string          `json:"type"`
	ChatID    string          `json:"chat_id"`
	SenderID  string          `json:"sender_id"`
	Content   string          `json:"content"`
	Timestamp time.Time       `json:"timestamp"`
	Data      json.RawMessage `json:"data,omitempty"`
}

// NewHub creates a new hub
func NewHub(messageStore *db.MessageStore, groupMessageStore *db.GroupMessageStore) *Hub {
	return &Hub{
		clients:           make(map[string]*Client),
		register:          make(chan *Client),
		unregister:        make(chan *Client),
		messageStore:      messageStore,
		groupMessageStore: groupMessageStore,
	}
}

// Run starts the hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.ID] = client
			h.mu.Unlock()
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.ID]; ok {
				delete(h.clients, client.ID)
				close(client.Send)
			}
			h.mu.Unlock()
		}
	}
}

// SendToChat sends a message to all clients in a chat
func (h *Hub) SendToChat(chatID string, message []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, client := range h.clients {
		if client.ChatIDs[chatID] {
			select {
			case client.Send <- message:
			default:
				close(client.Send)
				delete(h.clients, client.ID)
			}
		}
	}
}

// SendToUser sends a message to a specific user
func (h *Hub) SendToUser(userID string, message []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, client := range h.clients {
		if client.UserID == userID {
			select {
			case client.Send <- message:
			default:
				close(client.Send)
				delete(h.clients, client.ID)
			}
		}
	}
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Configure properly in production
	},
}

// ServeWs handles websocket requests from clients
func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request, userID string) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	clientID, err := handlers.GenerateSessionID()
	if err != nil {
		log.Println(err)
		return
	}

	client := &Client{
		ID:      clientID,
		UserID:  userID,
		Conn:    conn,
		Hub:     hub,
		Send:    make(chan []byte, 256),
		ChatIDs: make(map[string]bool),
	}

	// Register client
	client.Hub.register <- client

	// Start goroutines for reading and writing
	go client.readPump()
	go client.writePump()
}

// readPump pumps messages from the websocket to the hub
func (c *Client) readPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(512 * 1024) // 512KB
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		// Parse message
		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("error parsing message: %v", err)
			continue
		}

		// Handle different message types
		switch msg.Type {
		case "join_chat":
			// Add chat to client's chats
			c.ChatIDs[msg.ChatID] = true

			// Notify client joined
			joinMsg := Message{
				Type:      "user_joined",
				ChatID:    msg.ChatID,
				SenderID:  c.UserID,
				Timestamp: time.Now(),
			}
			joinMsgBytes, _ := json.Marshal(joinMsg)
			c.Hub.SendToChat(msg.ChatID, joinMsgBytes)

		case "leave_chat":
			// Remove chat from client's chats
			delete(c.ChatIDs, msg.ChatID)

			// Notify client left
			leaveMsg := Message{
				Type:      "user_left",
				ChatID:    msg.ChatID,
				SenderID:  c.UserID,
				Timestamp: time.Now(),
			}
			leaveMsgBytes, _ := json.Marshal(leaveMsg)
			c.Hub.SendToChat(msg.ChatID, leaveMsgBytes)

		case "private_message":
			// Validate sender
			if msg.SenderID != c.UserID {
				log.Printf("invalid sender ID: %s != %s", msg.SenderID, c.UserID)
				continue
			}

			// Save message to database
			dbMsg := &models.Message{
				SenderID:   msg.SenderID,
				ReceiverID: msg.ChatID, // For private messages, ChatID is the receiver's ID
				Content:    msg.Content,
			}
			if err := c.Hub.messageStore.Create(nil, dbMsg); err != nil {
				log.Printf("error saving private message: %v", err)
			}

			// Broadcast to recipient
			msg.Timestamp = time.Now()
			msgBytes, _ := json.Marshal(msg)
			c.Hub.SendToUser(msg.ChatID, msgBytes)

			// Send back to sender for confirmation
			c.Send <- msgBytes

		case "group_message":
			// Validate sender
			if msg.SenderID != c.UserID {
				log.Printf("invalid sender ID: %s != %s", msg.SenderID, c.UserID)
				continue
			}

			// Save message to database
			dbMsg := &models.GroupMessage{
				GroupID:  msg.ChatID,
				SenderID: msg.SenderID,
				Content:  msg.Content,
			}
			if err := c.Hub.groupMessageStore.Create(nil, dbMsg); err != nil {
				log.Printf("error saving group message: %v", err)
			}

			// Broadcast to all group members
			msg.Timestamp = time.Now()
			msgBytes, _ := json.Marshal(msg)
			c.Hub.SendToChat(msg.ChatID, msgBytes)
		}
	}
}

// writePump pumps messages from the hub to the websocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				// The hub closed the channel
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages to the current websocket message
			n := len(c.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.Send)
			}

			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Handler for websocket connections
type Handler struct {
	Hub *Hub
}

// NewHandler creates a new websocket handler
func NewHandler(hub *Hub) *Handler {
	return &Handler{
		Hub: hub,
	}
}

// HandleWebsocket handles websocket connections
func (h *Handler) HandleWebsocket(w http.ResponseWriter, r *http.Request, userID string) {
	ServeWs(h.Hub, w, r, userID)
}