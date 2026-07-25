package realtime

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

const channel = "gograbtask:events"

type Event struct {
	Type      string    `json:"type"`
	TaskID    string    `json:"task_id,omitempty"`
	Message   string    `json:"message,omitempty"`
	Count     int       `json:"count,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

type client struct {
	id   string
	conn *websocket.Conn
	send chan []byte
	once sync.Once
}

type Broker struct {
	redis   *redis.Client
	logger  *slog.Logger
	mu      sync.RWMutex
	clients map[string]*client
}

func NewBroker(redisClient *redis.Client, logger *slog.Logger) *Broker {
	return &Broker{
		redis: redisClient, logger: logger, clients: make(map[string]*client),
	}
}

func (b *Broker) Run(ctx context.Context) {
	sub := b.redis.Subscribe(ctx, channel)
	defer func() { _ = sub.Close() }()
	for {
		message, err := sub.ReceiveMessage(ctx)
		if err != nil {
			if ctx.Err() == nil {
				b.logger.Error("realtime subscription stopped", "error", err)
			}
			return
		}
		b.broadcastLocal([]byte(message.Payload))
	}
}

func (b *Broker) Publish(ctx context.Context, event Event) {
	event.Timestamp = time.Now().UTC()
	body, err := json.Marshal(event)
	if err != nil {
		b.logger.Error("encode realtime event", "error", err)
		return
	}
	if err := b.redis.Publish(ctx, channel, body).Err(); err != nil {
		b.logger.Error("publish realtime event", "error", err)
	}
}

func (b *Broker) Add(conn *websocket.Conn) {
	c := &client{id: uuid.NewString(), conn: conn, send: make(chan []byte, 32)}
	b.mu.Lock()
	b.clients[c.id] = c
	b.mu.Unlock()
	go b.readLoop(c)
	go b.writeLoop(c)
}

func (b *Broker) readLoop(c *client) {
	defer b.remove(c)
	c.conn.SetReadLimit(1024)
	_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	})
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
	}
}

func (b *Broker) writeLoop(c *client) {
	defer b.remove(c)
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				return
			}
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (b *Broker) remove(c *client) {
	c.once.Do(func() {
		b.mu.Lock()
		delete(b.clients, c.id)
		b.mu.Unlock()
		_ = c.conn.Close()
	})
}

func (b *Broker) broadcastLocal(body []byte) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, c := range b.clients {
		select {
		case c.send <- body:
		default:
			_ = c.conn.Close()
		}
	}
}
