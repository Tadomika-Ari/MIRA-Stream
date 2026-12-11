package core

import (
	"context"
	_ "modernc.org/sqlite"
)
type UserConfig struct {
	Name        string `toml:"name" json:"name"`
	Description string `toml:"description" json:"description"`
	IsAdmin 	bool   `toml:"is_admin" json:"is_admin"`
	PP          string `toml:"pp" json:"pp"`
	NSFW        bool   `toml:"nsfw" json:"nsfw"`
}

type Room struct {
	Id int
	RoomName string
	Owner string
	MaxPlace int
}

type conf struct {
	Server struct {
		Port     int    `toml:"port"`
		Host     string `toml:"host"`
		Database string `toml:"database"`
	} `toml:"server"`
	Folder struct {
		VideoF   string `toml:"video_f"`
		WebtoonF string `toml:"webtoon_f"`
	} `toml:"folder"`
	Path        string	`toml:"-"`
	StartStatut int		`toml:"-"`
	SessionShare struct {
		OnInternet bool 	`toml:"on_internet"`
		Ctx	context.Context `toml:"-"`
		CancelFunction context.CancelFunc 	`toml:"-"`
		SessionShareUrl string 			  	`toml:"-"`
		Room []Room						  	`toml:"-"`
	} `toml:"sessionshare"`
	Management  struct {
		Users []UserConfig `toml:"users"`
	} `toml:"management"`
}

type Conf = conf