package main

import (
	"context"
	"goredis/utils"
	"testing"

	"github.com/redis/go-redis/v9"
)

func TestSet_ReturnsOk(t *testing.T) {
	testServer, _ := utils.GetServer(utils.Config{
		LnPort: ":8000",
	})
	go testServer.Start()
	goredis := redis.NewClient(&redis.Options{
		Addr:     "localhost:8000",
		Password: "", // no password
		DB:       0,  // use default DB
		Protocol: 2,
	})
	ctx := context.Background()
	goredis.Set(ctx, "key", "value", 0)
	value, _ := goredis.Get(ctx, "key").Result()
	if value != "value" {
		t.Fail()
	}
}
