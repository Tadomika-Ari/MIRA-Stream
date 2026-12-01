package sessionshare

import (
	"math/rand/v2"
	core "server/server/core"
)

type Room struct {
	Id int
	RoomName string
	Owner string
	MaxPlace int
}

type RequestCreateRoom struct {
	RoomName string `json:"roomname"`
	User string		`json:"user"`
	MaxPlace int	`json:"maxplace"`
}

func CreateRoom(cfg *core.Conf, request RequestCreateRoom) (core.Room, error) {
	var room core.Room
	room.Id = rand.IntN(9999)
	if request.MaxPlace == 0 {
		room.MaxPlace = 2
	} else {
		room.MaxPlace = request.MaxPlace

	}
	room.RoomName = request.RoomName
	room.Owner = request.User
	cfg.SessionShare.Room = append(cfg.SessionShare.Room, room)
	return room, nil
}