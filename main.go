package main

import "goredis/utils"

func main() {
	srv := utils.GetServer(utils.Config{
		LnPort: ":3000",
	})
	srv.Start()
}
