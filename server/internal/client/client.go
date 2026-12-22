package client

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/los-dogos-studio/gurian-belote/server/internal/room"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
	sendBufferSize = 16

	CloseCodeConnectionReplaced = 4002
)

type RoomTracker interface {
	SetUserRoom(userId string, c *Client, r *room.Room)
}

type Client struct {
	UserId      string
	conn        *websocket.Conn
	send        chan []byte
	done        chan struct{}
	closeOnce   sync.Once
	closeCode   int
	closeReason string
	roomManager *room.RoomManager
	tracker     RoomTracker
	room        *room.Room
}

func NewClient(
	userId string,
	conn *websocket.Conn,
	r *room.Room,
	rm *room.RoomManager,
	tracker RoomTracker,
) *Client {
	return &Client{
		UserId:      userId,
		conn:        conn,
		send:        make(chan []byte, sendBufferSize),
		done:        make(chan struct{}),
		roomManager: rm,
		tracker:     tracker,
		room:        r,
	}
}

func (c *Client) Send(msg []byte) {
	select {
	case <-c.done:
		return
	default:
	}

	select {
	case c.send <- msg:
	case <-c.done:
	default:
		c.abort()
	}
}

func (c *Client) Close() {
	c.CloseWithCode(websocket.CloseNormalClosure, "")
}

func (c *Client) CloseWithCode(code int, reason string) {
	c.closeOnce.Do(func() {
		c.closeCode = code
		c.closeReason = reason
		close(c.done)
	})
}

func (c *Client) abort() {
	c.closeOnce.Do(func() {
		log.Printf("client %s: send buffer full, closing connection", c.UserId)
		c.closeCode = websocket.CloseNormalClosure
		close(c.done)
		if c.conn != nil {
			_ = c.conn.Close()
		}
	})
}

func (c *Client) Start() {
	go c.writePump()
	go c.readPump()
}

func (c *Client) readPump() {
	defer func() {
		if c.room != nil {
			c.room.Leave(c.UserId, c)
		}
		c.Close()
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	if err := c.conn.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
		return
	}
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("client %s: read error: %v", c.UserId, err)
			}
			return
		}

		c.handleMessage(msg)
	}
}

func (c *Client) handleMessage(msg []byte) {
	cmd, err := ParseCmd(msg)
	if err != nil {
		log.Printf("client %s: error parsing command: %v", c.UserId, err)
		c.sendError("invalid command")
		return
	}

	cmdContext := CmdContext{
		client:      c,
		roomManager: c.roomManager,
	}

	if err := cmd.HandleCommand(&cmdContext); err != nil {
		c.sendError(err.Error())
		return
	}
}

func (c *Client) sendError(message string) {
	errMsgJson, err := json.Marshal(ErrorMessage{Error: message})
	if err != nil {
		log.Printf("client %s: error marshaling error message: %v", c.UserId, err)
		return
	}
	c.Send(errMsgJson)
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Close()
		_ = c.conn.Close()
	}()

	writeClose := func() {
		code := c.closeCode
		if code == 0 {
			code = websocket.CloseNormalClosure
		}
		_ = c.conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(code, c.closeReason),
			time.Now().Add(writeWait),
		)
	}

	for {
		select {
		case <-c.done:
			writeClose()
			return
		default:
		}

		select {
		case <-c.done:
			writeClose()
			return
		case msg := <-c.send:
			if err := c.conn.SetWriteDeadline(time.Now().Add(writeWait)); err != nil {
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			if err := c.conn.SetWriteDeadline(time.Now().Add(writeWait)); err != nil {
				return
			}
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
