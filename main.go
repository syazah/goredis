package main

import (
	"goredis/utils"
	"log/slog"
)

// func main() {
// 	content := "*3\r\n$3\r\nSET\r\n$4\r\nname\r\n$5\r\nazaan\r\n"
// 	err := os.WriteFile("RESP.txt", []byte(content), 0644)
// 	file, err := os.Open("RESP.txt")
// 	if err != nil {
// 		slog.Error("Something went wrong ", err)
// 		return
// 	}
// 	defer file.Close()
// 	commandsArray, err := utils.ParseCommands(file)
// 	if err != nil {
// 		return
// 	}
// 	fmt.Println(commandsArray)
// }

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
