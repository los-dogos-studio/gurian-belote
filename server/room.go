package server

import (
	"encoding/json"
	"errors"
	"log"
	"math/rand/v2"
	"strconv"
	"sync"

	"github.com/los-dogos-studio/gurian-belote/game"
)

type RoomManager struct {
	rooms  map[string]*Room
	nextId int
	mu     sync.Mutex
}

func NewRoomManager() *RoomManager {
	return &RoomManager{
		rooms:  make(map[string]*Room),
		nextId: 1,
	}
}

func (m *RoomManager) CreateRoom() *Room {
	m.mu.Lock()
	defer m.mu.Unlock()
	roomId := m.nextId
	m.nextId++
	room := NewRoom(strconv.Itoa(roomId))
	go room.run()
	m.rooms[room.Id] = room
	return room
}

func (m *RoomManager) GetRoom(roomId string) (*Room, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	room, exists := m.rooms[roomId]
	return room, exists
}

func (m *RoomManager) DeleteRoom(roomId string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if room, exists := m.rooms[roomId]; exists {
		room.Stop()
		delete(m.rooms, roomId)
	}
}

type member struct {
	playerId game.PlayerId
	team     game.TeamId
	client   *Client
}

type roomCommand struct {
	run   func(r *Room) error
	reply chan error
}

type leave struct {
	userId string
	client *Client
}

type Room struct {
	Id string

	game    game.BeloteGame
	users   map[string]*member
	started bool

	commands   chan roomCommand
	unregister chan leave
	stop       chan struct{}
	stopOnce   sync.Once
}

var (
	ErrRoomFull           = errors.New("room: room is full")
	ErrPlayerNotFound     = errors.New("room: player not found")
	ErrTeamsNotBalanced   = errors.New("room: teams are not balanced")
	ErrGameAlreadyStarted = errors.New("room: game already started")
	ErrRoomClosed         = errors.New("room: room is closed")
)

func NewRoom(id string) *Room {
	return &Room{
		Id:         id,
		game:       game.NewBeloteGame(),
		users:      make(map[string]*member),
		started:    false,
		commands:   make(chan roomCommand),
		unregister: make(chan leave),
		stop:       make(chan struct{}),
	}
}

func (r *Room) run() {
	for {
		select {
		case cmd := <-r.commands:
			err := cmd.run(r)
			if err == nil {
				r.broadcast()
			}
			cmd.reply <- err
		case l := <-r.unregister:
			if m, ok := r.users[l.userId]; ok && m.client == l.client {
				m.client = nil
			}
		case <-r.stop:
			return
		}
	}
}

func (r *Room) do(fn func(r *Room) error) error {
	select {
	case <-r.stop:
		return ErrRoomClosed
	default:
	}

	reply := make(chan error, 1)
	select {
	case r.commands <- roomCommand{run: fn, reply: reply}:
	case <-r.stop:
		return ErrRoomClosed
	}

	select {
	case err := <-reply:
		return err
	case <-r.stop:
		return ErrRoomClosed
	}
}

func (r *Room) Join(userId string, client *Client) error {
	return r.do(func(r *Room) error {
		if m, ok := r.users[userId]; ok {
			m.client = client
			return nil
		}

		if r.started {
			return ErrGameAlreadyStarted
		}

		if len(r.users) >= game.NUM_PLAYERS {
			return ErrRoomFull
		}

		r.users[userId] = &member{
			playerId: game.NoPlayerId,
			team:     game.Team1,
			client:   client,
		}

		return nil
	})
}

func (r *Room) Leave(userId string, client *Client) {
	select {
	case <-r.stop:
		return
	default:
	}

	select {
	case r.unregister <- leave{userId: userId, client: client}:
	case <-r.stop:
	}
}

func (r *Room) ChooseTeam(userId string, team game.TeamId) error {
	return r.do(func(r *Room) error {
		m, ok := r.users[userId]
		if !ok {
			return ErrPlayerNotFound
		}

		if r.started {
			return ErrGameAlreadyStarted
		}

		m.team = team
		return nil
	})
}

func (r *Room) StartGame() error {
	return r.do(func(r *Room) error {
		if r.started {
			return ErrGameAlreadyStarted
		}

		if err := r.assignPlayerIds(); err != nil {
			return err
		}

		r.game.Start()
		r.started = true
		return nil
	})
}

func (r *Room) PlayTurn(userId string, play func(playerId game.PlayerId, g *game.BeloteGame) error) error {
	return r.do(func(r *Room) error {
		m, ok := r.users[userId]
		if !ok {
			return ErrPlayerNotFound
		}

		return play(m.playerId, &r.game)
	})
}

func (r *Room) Stop() {
	r.stopOnce.Do(func() {
		close(r.stop)
	})
}

func (r *Room) broadcast() {
	for userId, m := range r.users {
		if m.client == nil {
			continue
		}

		userState, err := r.dumpUserState(userId)
		if err != nil {
			log.Println("Error dumping user state:", err)
			continue
		}

		userStateJson, err := json.Marshal(userState)
		if err != nil {
			log.Println("Error marshalling user state to JSON:", err)
			continue
		}

		m.client.Send(userStateJson)
	}
}

func (r *Room) assignPlayerIds() error {
	if err := r.checkBalance(); err != nil {
		return err
	}

	used := make(map[game.PlayerId]bool)

	for _, m := range r.users {
		if m.team == game.Team1 {
			if used[game.Player3] || (!used[game.Player1] && (rand.IntN(2) == 0)) {
				m.playerId = game.Player1
				used[game.Player1] = true
			} else {
				m.playerId = game.Player3
				used[game.Player3] = true
			}
		} else {
			if used[game.Player4] || (!used[game.Player2] && rand.IntN(2) == 0) {
				m.playerId = game.Player2
				used[game.Player2] = true
			} else {
				m.playerId = game.Player4
				used[game.Player4] = true
			}
		}
	}

	return nil
}

func (r *Room) checkBalance() error {
	team1Count, team2Count := 0, 0
	for _, m := range r.users {
		if m.team == game.Team1 {
			team1Count++
		} else {
			team2Count++
		}
	}

	if team1Count != 2 || team2Count != 2 {
		return ErrTeamsNotBalanced
	}

	return nil
}
