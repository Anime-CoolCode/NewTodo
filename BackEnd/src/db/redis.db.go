package db

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

var RD_client *redis.Client

func ConnectRedis() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Couldn't load env")
	}

	Redis_add := os.Getenv("REDIS_ADD")
	Redis_pass := os.Getenv("REDIS_PASS")

	rd := redis.NewClient(&redis.Options{
		Addr:     Redis_add,
		Password: Redis_pass,
		DB:       0,
	})
	RD_client = rd

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client := rd.Ping(ctx)

	pong, err := client.Result()
	if err != nil {
		log.Fatal("cannot connect to redis ", err)
	}

	log.Println("Redis connected : ", pong)

}
