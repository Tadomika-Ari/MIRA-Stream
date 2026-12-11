package sessionshare

import (
	"errors"
	core "server/server/core"
)

type RequestDeleteRoom struct {
	User string `json:"user"`
	RoomId int	`json:"roomid"`
}

func DeleteRoom(cfg *core.Conf, request RequestDeleteRoom) (error) {
	for i, roomCheck := range cfg.SessionShare.Room {
		if roomCheck.Id != request.RoomId {
			continue
		}
		if roomCheck.Owner != request.User {
			continue
		}
		cfg.SessionShare.Room = append(cfg.SessionShare.Room[:i], cfg.SessionShare.Room[i+1:]...)
		return nil
	}
	return errors.New("Error: room not found")
}