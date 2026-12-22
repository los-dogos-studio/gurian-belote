package client

type StartGameCmd struct{}

func NewStartGameCmd(msg []byte) (Cmd, error) {
	return &StartGameCmd{}, nil
}

func (c *StartGameCmd) HandleCommand(context *CmdContext) error {
	client := context.client

	if client.room == nil {
		return ErrUserNotInRoom
	}

	return client.room.StartGame()
}
