package client

import "github.com/los-dogos-studio/gurian-belote/server/internal/room"

type CmdContext struct {
	client      *Client
	roomManager *room.RoomManager
}

type Cmd interface {
	HandleCommand(context *CmdContext) error
}
