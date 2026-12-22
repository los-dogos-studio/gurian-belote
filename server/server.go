package server

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	WsCloseCodeInvalidSession     = 4001
	WsCloseCodeConnectionReplaced = 4002
)

type sessionIdMsg struct {
	SessionId string `json:"sessionId"`
}

type user struct {
	connectMu sync.Mutex
	client    *Client
	room      *Room
}

type Server struct {
	upgrader       websocket.Upgrader
	sessionManager *SessionManager
	roomManager    *RoomManager
	users          map[string]*user
	mu             sync.Mutex
}

func checkOrigin(r *http.Request) bool {
	return true // TODO
}

func NewServer() *Server {
	return &Server{
		upgrader: websocket.Upgrader{
			CheckOrigin:     checkOrigin,
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		sessionManager: NewSessionManager(),
		roomManager:    NewRoomManager(),
		users:          make(map[string]*user),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", s.handleWs)
	return mux
}

func (s *Server) Start() error {
	return http.ListenAndServe(":8080", s.Handler())
}

func (s *Server) handleWs(w http.ResponseWriter, r *http.Request) {
	log.Println("New connection from:", r.RemoteAddr)

	userIdParam := r.URL.Query().Get("userId")
	if userIdParam == "" {
		http.Error(w, "userId is required", http.StatusBadRequest)
		return
	}

	ws, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Failed to upgrade to websocket:", err)
		return
	}

	sessionIdParam := r.URL.Query().Get("sessionId")

	sessionId, err := s.authenticateUser(userIdParam, sessionIdParam)
	if errors.Is(err, ErrNotAuthenticated) {
		wsmsg := websocket.FormatCloseMessage(WsCloseCodeInvalidSession, "User not authenticated")
		_ = ws.WriteControl(websocket.CloseMessage, wsmsg, time.Now().Add(time.Second))
		_ = ws.Close()
		return
	}
	if err != nil {
		log.Println("Failed to authenticate user:", err)
		_ = ws.Close()
		return
	}

	s.HandleUserConnection(userIdParam, sessionId, ws)
}

func (s *Server) authenticateUser(userId string, sessionId string) (string, error) {
	if sessionId == "" {
		return s.sessionManager.CreateSession(userId)
	}

	err := s.sessionManager.AuthUser(userId, sessionId)
	return sessionId, err
}

func (s *Server) HandleUserConnection(
	userId string,
	sessionId string,
	ws *websocket.Conn,
) {
	s.mu.Lock()
	u := s.users[userId]
	if u == nil {
		u = &user{}
		s.users[userId] = u
	}
	s.mu.Unlock()

	u.connectMu.Lock()
	defer u.connectMu.Unlock()

	s.mu.Lock()
	if u.client != nil {
		u.client.CloseWithCode(WsCloseCodeConnectionReplaced, "connection replaced")
	}
	userRoom := u.room
	c := NewClient(userId, ws, userRoom, s.roomManager, s)
	u.client = c
	s.mu.Unlock()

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

func (s *Server) setUserRoom(userId string, c *Client, r *Room) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if u := s.users[userId]; u != nil && u.client == c {
		u.room = r
	}
}
