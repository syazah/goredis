package main

import (
	"goredis/utils"
	"log/slog"
)

func main() {
	srv, srvErr := utils.GetServer(utils.Config{
		LnPort: ":3000",
	})
	if srvErr != nil {
		slog.Error("Server Cannot be fetched:", slog.Any("error", srvErr.Error()))
		return
	}
	startErr := srv.Start()
	if startErr != nil {
		slog.Error("Server Cannot be started:", slog.Any("error", startErr.Error()))
		return
	}
}
