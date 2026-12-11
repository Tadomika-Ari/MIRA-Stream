package sessionshare

import (
	"fmt"
	core "server/server/core"
)

func AllRoom(cfg core.Conf) {
	fmt.Println("DEBUG", cfg.SessionShare.Room)
}