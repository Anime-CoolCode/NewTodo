package db

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

var rd_client *redis.Client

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
	rd_client = rd

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client := rd.Ping(ctx)

	pong, err := client.Result()
	if err != nil {
		log.Fatal("cannot connect to redis ", err)
	}

	log.Println("Redis connected : ", pong)
}

/*
sessionID is the key for the set
userId is the data for the set
*/
func RedisAddSessionId(c fiber.Ctx, userId string, expTime time.Duration, sessionID string) (string, error) {

	result, err := rd_client.Set(c, "session:"+sessionID, userId, expTime).Result()
	return result, err
}

func RedisIsSessioidValid(c fiber.Ctx, sessionID string) (bool, string) {
	result, err := rd_client.Get(c, "session:"+sessionID).Result()

	if err != nil && err != redis.Nil {
		return false, "redis error"
	}
	if err == redis.Nil || result == "" {
		return false, "session non-existent"
	}

	return true, result
}

func RedisRemoveSession(c fiber.Ctx, sessionID string) error {
	count, err := rd_client.Del(c, "session:"+sessionID).Result()
	fmt.Println("count : ", count)
	return err
}
