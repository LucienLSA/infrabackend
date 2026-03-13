package ws

import (
	"time"

	"github.com/gorilla/websocket"
)

type AlertHub struct {
    register   chan *Client
    unregister chan *Client
    broadcast  chan []byte
    clients    map[*Client]bool
    registerSub   chan chan []byte
    unregisterSub chan chan []byte
    subscribers   map[chan []byte]bool
}

func NewHub() *AlertHub {
    return &AlertHub{register: make(chan *Client), unregister: make(chan *Client), broadcast: make(chan []byte, 128), clients: map[*Client]bool{}, registerSub: make(chan chan []byte), unregisterSub: make(chan chan []byte), subscribers: map[chan []byte]bool{}}
}

func (h *AlertHub) Run() {
    for {
        select {
        case c := <-h.register:
            h.clients[c] = true
        case c := <-h.unregister:
            if _, ok := h.clients[c]; ok {
                delete(h.clients, c)
                close(c.send)
                c.conn.Close()
            }
        case ch := <-h.registerSub:
            h.subscribers[ch] = true
        case ch := <-h.unregisterSub:
            if _, ok := h.subscribers[ch]; ok {
                delete(h.subscribers, ch)
                close(ch)
            }
        case msg := <-h.broadcast:
            for c := range h.clients {
                select {
                case c.send <- msg:
                default:
                }
            }
            for ch := range h.subscribers {
                select {
                case ch <- msg:
                default:
                }
            }
        }
    }
}

func (h *AlertHub) Publish(b []byte) {
    select {
    case h.broadcast <- b:
    default:
    }
}

func (h *AlertHub) Subscribe() chan []byte {
    ch := make(chan []byte, 128)
    h.registerSub <- ch
    return ch
}

func (h *AlertHub) Unsubscribe(ch chan []byte) {
    h.unregisterSub <- ch
}

type Client struct {
	conn *websocket.Conn
	send chan []byte
}

func NewClient(conn *websocket.Conn) *Client {
	return &Client{conn: conn, send: make(chan []byte, 128)}
}

func (c *Client) Conn() *websocket.Conn { return c.conn }
func (c *Client) Send() chan []byte     { return c.send }

func (c *Client) WritePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case msg, ok := <-c.send:
			if !ok {
				return
			}
			_ = c.conn.WriteMessage(websocket.TextMessage, msg)
		case <-ticker.C:
			_ = c.conn.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(5*time.Second))
		}
	}
}

type Unregisterer interface{ Unregister(c *Client) }

func (c *Client) ReadPump(h Unregisterer) {
	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			h.Unregister(c)
			return
		}
	}
}

func (h *AlertHub) Register(c *Client)   { h.register <- c }
func (h *AlertHub) Unregister(c *Client) { h.unregister <- c }
