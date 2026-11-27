package sessionshare

import (
	core "server/server/core"
)

func PingRoom(cfg core.Conf, ping int) (bool) {
	for _, roomCheck := range cfg.SessionShare.Room {
		if roomCheck.Id != ping {
			continue
		}
		return true
	}
	return false
}