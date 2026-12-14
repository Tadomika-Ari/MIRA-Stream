package sql

import (
	"fmt"
	"database/sql"
	_ "modernc.org/sqlite"
	"os"
	"github.com/BurntSushi/toml"
	core "server/server/core"
)

func deleteUsersConf(name string, cfg *core.Conf) {
	path := "config/config.toml"
	data, _ := os.ReadFile(path)

	var content core.Conf
	toml.Unmarshal(data, &content)

	for i, tmpUser := range cfg.Management.Users {
		if tmpUser.Name != name {
			continue
		}
		cfg.Management.Users = append(cfg.Management.Users[:i], cfg.Management.Users[i+1:]...)
		content.Management.Users = append(content.Management.Users[:i], content.Management.Users[i+1:]...)
	}

	newData, err := toml.Marshal(content)
	if err != nil {
		fmt.Println("error marchal")
	}
	os.WriteFile(path, newData, 0644)
}

func DeleteUser(name string, cfg *core.Conf) []UserConfig {
	if name == "admin" {
		fmt.Println("Admin delete cancel")
		return nil
	}
	for _, tmpUser := range cfg.Management.Users {
		if name == tmpUser.Name && tmpUser.IsAdmin == true {
			fmt.Println("Admin permission detected. Delete user in config file")
			return nil
		}
	}
	path, err := GetDatabasePath()
	if err != nil {
		fmt.Println("ERROR with get database path ")
		return nil
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		fmt.Println("ERROR DEBUG 2")
		return nil
	}
	defer db.Close()
	_, err = db.Exec(`
		DELETE FROM users WHERE account == (?) 
	`, name)

	var list_users []UserConfig
	list_users = GetUsers()
	deleteUsersConf(name, cfg)
	return list_users
}
