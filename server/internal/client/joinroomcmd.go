package client

import (
	"encoding/json"
)

type JoinRoomCmd struct {
	RoomId string
}

func NewJoinRoomCmd(msg []byte) (Cmd, error) {
	joinRoomCmd := JoinRoomCmd{}

	err := json.Unmarshal(msg, &joinRoomCmd)
	if err != nil {
		return nil, err
	}

	return &joinRoomCmd, nil
}

func (c *JoinRoomCmd) HandleCommand(context *CmdContext) error {
	client := context.client
	roomManager := context.roomManager

	if client.room != nil {
		return ErrUserAlreadyInRoom
	}

	userRoom, ok := roomManager.GetRoom(c.RoomId)
	if !ok {
		return ErrRoomNotFound
	}

	err := userRoom.Join(client.UserId, client)
	if err != nil {
		return err
	}

	client.room = userRoom
	if client.tracker != nil {
		client.tracker.SetUserRoom(client.UserId, client, userRoom)
	}
	return nil
}
