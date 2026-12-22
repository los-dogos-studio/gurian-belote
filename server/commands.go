package server

import (
	"encoding/json"
	"errors"

	"github.com/los-dogos-studio/gurian-belote/game"
)

var (
	ErrMessageUnmarshal  = errors.New("failed to unmarshal message")
	ErrUnknownCommand    = errors.New("unknown command")
	ErrInvalidCmdType    = errors.New("invalid command type")
	ErrInvalidTeamId     = errors.New("invalid team id")
	ErrInvalidCmdParams  = errors.New("invalid command parameters")
	ErrUserAlreadyInRoom = errors.New("user already in room")
	ErrUserNotInRoom     = errors.New("user not in room")
	ErrRoomNotFound      = errors.New("room not found")
)

type parseError struct {
	err error
}

func (e parseError) Error() string { return e.err.Error() }
func (e parseError) Unwrap() error { return e.err }

type commandEnvelope struct {
	Command string `json:"command"`
}

type joinRoomCmd struct {
	RoomId string `json:"roomId"`
}

type chooseTeamCmd struct {
	TeamId game.TeamId `json:"teamId"`
}

type playTurnCmd struct {
	Move json.RawMessage `json:"move"`
}

type acceptTrumpMove struct {
	Accepted bool `json:"accepted"`
}

type selectTrumpMove struct {
	Suit *game.Suit `json:"suit"`
}

type playCardMove struct {
	Card             game.Card `json:"card"`
	SkipDeclarations bool      `json:"skipDeclarations"`
}

func (c *Client) dispatchCommand(msg []byte) error {
	var env commandEnvelope
	if err := json.Unmarshal(msg, &env); err != nil {
		return parseError{ErrMessageUnmarshal}
	}

	switch env.Command {
	case "newRoom", "createRoom": // TODO: remove newRoom alias
		return c.handleCreateRoom()
	case "joinRoom":
		return c.handleJoinRoom(msg)
	case "chooseTeam":
		return c.handleChooseTeam(msg)
	case "startGame":
		return c.handleStartGame()
	case "playTurn":
		return c.handlePlayTurn(msg)
	default:
		return parseError{ErrUnknownCommand}
	}
}

func (c *Client) handleCreateRoom() error {
	if c.room != nil {
		return ErrUserAlreadyInRoom
	}

	userRoom := c.roomManager.CreateRoom()
	if err := userRoom.Join(c.UserId, c); err != nil {
		c.roomManager.DeleteRoom(userRoom.Id)
		return err
	}

	c.room = userRoom
	if c.server != nil {
		c.server.setUserRoom(c.UserId, c, userRoom)
	}
	return nil
}

func (c *Client) handleJoinRoom(msg []byte) error {
	var cmd joinRoomCmd
	if err := json.Unmarshal(msg, &cmd); err != nil {
		return parseError{err}
	}

	if c.room != nil {
		return ErrUserAlreadyInRoom
	}

	userRoom, ok := c.roomManager.GetRoom(cmd.RoomId)
	if !ok {
		return ErrRoomNotFound
	}

	if err := userRoom.Join(c.UserId, c); err != nil {
		return err
	}

	c.room = userRoom
	if c.server != nil {
		c.server.setUserRoom(c.UserId, c, userRoom)
	}
	return nil
}

func (c *Client) handleChooseTeam(msg []byte) error {
	var cmd chooseTeamCmd
	if err := json.Unmarshal(msg, &cmd); err != nil {
		return parseError{err}
	}

	if cmd.TeamId != game.Team1 && cmd.TeamId != game.Team2 {
		return ErrInvalidTeamId
	}

	if c.room == nil {
		return ErrUserNotInRoom
	}

	return c.room.ChooseTeam(c.UserId, cmd.TeamId)
}

func (c *Client) handleStartGame() error {
	if c.room == nil {
		return ErrUserNotInRoom
	}

	return c.room.StartGame()
}

func (c *Client) handlePlayTurn(msg []byte) error {
	var cmd playTurnCmd
	if err := json.Unmarshal(msg, &cmd); err != nil {
		return parseError{err}
	}

	if cmd.Move == nil {
		return parseError{ErrInvalidCmdParams}
	}

	moveFn, err := parseGameMove(cmd.Move)
	if err != nil {
		return err
	}

	if c.room == nil {
		return ErrUserNotInRoom
	}

	return c.room.PlayTurn(c.UserId, moveFn)
}

func parseGameMove(data json.RawMessage) (func(game.PlayerId, *game.BeloteGame) error, error) {
	var env commandEnvelope
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, err
	}

	switch env.Command {
	case "acceptTrump":
		var move acceptTrumpMove
		if err := json.Unmarshal(data, &move); err != nil {
			return nil, err
		}
		return func(playerId game.PlayerId, g *game.BeloteGame) error {
			return g.AcceptTableTrump(playerId, move.Accepted)
		}, nil
	case "selectTrump":
		var move selectTrumpMove
		if err := json.Unmarshal(data, &move); err != nil {
			return nil, err
		}
		return func(playerId game.PlayerId, g *game.BeloteGame) error {
			return g.SelectTrump(playerId, move.Suit)
		}, nil
	case "playCard":
		var move playCardMove
		if err := json.Unmarshal(data, &move); err != nil {
			return nil, err
		}
		return func(playerId game.PlayerId, g *game.BeloteGame) error {
			return g.PlayCard(playerId, move.Card, move.SkipDeclarations)
		}, nil
	default:
		return nil, ErrInvalidCmdType
	}
}
