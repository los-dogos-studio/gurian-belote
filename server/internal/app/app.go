package app

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/los-dogos-studio/gurian-belote/server/internal/room"
	"github.com/los-dogos-studio/gurian-belote/server/internal/client"
)

type sessionIdMsg struct {
	SessionId string `json:"sessionId"`
}

type User struct {
	connectMu sync.Mutex
	client    *client.Client
	room      *room.Room
}

type App struct {
	users       map[string]*User
	roomManager room.RoomManager
	mu          sync.Mutex
}

func NewApp() App {
	return App{
		users:       make(map[string]*User),
		roomManager: room.NewRoomManager(),
	}
}

func (app *App) HandleUserConnection(
	userId string,
	sessionId string,
	ws *websocket.Conn,
) {
	app.mu.Lock()
	user := app.users[userId]
	if user == nil {
		user = &User{}
		app.users[userId] = user
	}
	app.mu.Unlock()

	user.connectMu.Lock()
	defer user.connectMu.Unlock()

	app.mu.Lock()
	if user.client != nil {
		user.client.CloseWithCode(client.CloseCodeConnectionReplaced, "connection replaced")
	}
	userRoom := user.room
	c := client.NewClient(userId, ws, userRoom, &app.roomManager, app)
	user.client = c
	app.mu.Unlock()

	msg, err := json.Marshal(sessionIdMsg{SessionId: sessionId})
	if err != nil {
		log.Printf("error marshaling sessionId for user %s: %v", userId, err)
		c.Close()
		_ = ws.Close()
		return
	}

	c.Send(msg)
	c.Start()
	if userRoom != nil {
		_ = userRoom.Join(userId, c)
	}
}

func (app *App) SetUserRoom(userId string, c *client.Client, r *room.Room) {
	app.mu.Lock()
	defer app.mu.Unlock()

	if u := app.users[userId]; u != nil && u.client == c {
		u.room = r
	}
}
