package sessionshare

import (
	"errors"
	core "server/server/core"
)

type RequestDeleteRoom struct {
	user string
	roomId int
}

func DeleteRoom(cfg core.Conf, request RequestDeleteRoom) (error) {
	for i, roomCheck := range cfg.SessionShare.Room {
		if roomCheck.Id != request.roomId {
			continue
		}
		if roomCheck.Owner != request.user {
			continue
		}
		cfg.SessionShare.Room = append(cfg.SessionShare.Room[:i], cfg.SessionShare.Room[i+1:]...)
		return nil
	}
	return errors.New("Error: room not found")
}