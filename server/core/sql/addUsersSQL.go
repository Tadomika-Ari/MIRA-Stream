package sql

import (
	"database/sql"
	"fmt"
	"os"
	core "server/server/core"

	"github.com/BurntSushi/toml"
	_ "modernc.org/sqlite"
)

func addUsersConf(name string, cfg *core.Conf) {
	path := "config/config.toml"
	data, _ := os.ReadFile(path)

	var content core.Conf
	toml.Unmarshal(data, &content)

	var newUser core.UserConfig
	newUser.Name = name
	newUser.Description = "just a test"
	newUser.PP = "default"
	newUser.NSFW = false
	cfg.Management.Users = append(cfg.Management.Users, newUser)
	content.Management.Users = append(content.Management.Users, newUser)

	newData, err := toml.Marshal(content)
	if err != nil {
		fmt.Println("error marchal")
	}
	os.WriteFile(path, newData, 0644)
}

func AddUsersSQL(name string, password string, cfg *core.Conf) error {
	path, err := GetDatabasePath()
	if err != nil {
		fmt.Println("ERROR with get database path ")
		return err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`
		INSERT OR IGNORE INTO users (account, description, isAdmin, pp, nsfw) 
		VALUES (?, ?, ?, ?, ?)
	`, name, "just a test", "false", "default", "false")
	addUsersConf(name, cfg)
	return nil
}