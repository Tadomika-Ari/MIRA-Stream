package sql

import (
	_ "modernc.org/sqlite"
)

type UserConfig struct {
	Name        string `toml:"name" json:"name"`
	Description string `toml:"description" json:"description"`
	IsAdmin 	bool   `toml:"is_admin" json:"is_admin"`
	PP          string `toml:"pp" json:"pp"`
	NSFW        bool   `toml:"nsfw" json:"nsfw"`
}

type conf struct {
	Folder struct {
		VideoF   string `toml:"video_f"`
		WebtoonF string `toml:"webtoon_f"`
	} `toml:"folder"`
	Server struct {
		Port     int    `toml:"port"`
		Host     string `toml:"host"`
		Database string `toml:"database"`
	} `toml:"server"`
	Path        string
	StartStatut int
	Management  struct {
		Users []UserConfig `toml:"users"`
	} `toml:"management"`
}

type Conf = conf
