package client

type CreateRoomCmd struct {
}

func NewCreateRoomCmd(msg []byte) (Cmd, error) {
	return &CreateRoomCmd{}, nil
}

func (c *CreateRoomCmd) HandleCommand(context *CmdContext) error {
	client := context.client
	roomManager := context.roomManager

	if client.room != nil {
		return ErrUserAlreadyInRoom
	}

	userRoom := roomManager.CreateRoom()

	err := userRoom.Join(client.UserId, client)
	if err != nil {
		roomManager.DeleteRoom(userRoom.Id)
		return err
	}

	client.room = userRoom
	if client.tracker != nil {
		client.tracker.SetUserRoom(client.UserId, client, userRoom)
	}
	return nil
}
