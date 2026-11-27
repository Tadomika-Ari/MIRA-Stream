package sessionshare

import (
	"errors"
	"context"
	core "server/server/core"
)

func StopSession(cfg core.Conf) (error) {
	cfg.SessionShare.CancelFunction()
	cfg.SessionShare.SessionShareUrl = ""
	if !errors.Is(cfg.SessionShare.Ctx.Err(), context.Canceled) {
		return errors.New("error with cancel function")
	}
	cfg.SessionShare.SessionShareUrl = ""
	return nil
}