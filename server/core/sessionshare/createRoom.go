package sessionshare

import (
	"math/rand/v2"
	core "server/server/core"
)

type room struct {
	id int
	roomName string
	owner string
	maxPlace int
}

type requestCreateRoom struct {
	roomName string
	user string
	maxPlace int
}

func CreateRoom(cfg core.Conf, request requestCreateRoom) (core.Room, error) {
	var room core.Room
	room.Id = rand.IntN(9999)
	if request.maxPlace == 0 {
		room.MaxPlace = 2
	} else {
		room.MaxPlace = request.maxPlace

	}
	room.Owner = request.user
	cfg.SessionShare.Room = append(cfg.SessionShare.Room, room)
	return room, nil
}