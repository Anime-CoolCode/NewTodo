package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI   string
	DBName     string
	RedisAddr  string
	RedisPass  string
	ServerHost string
	ServerPort string
}

var AppConfig *Config

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: could not load .env file:", err)
	}

	host := os.Getenv("Server_Host")
	if host == "" {
		host = "127.0.0.1"
	}

	port := os.Getenv("Server_Port")
	if port == "" {
		port = "3000"
	}

	AppConfig = &Config{
		MongoURI:   os.Getenv("mongo_URL"),
		DBName:     os.Getenv("DB_Name"),
		RedisAddr:  os.Getenv("REDIS_Add"),
		RedisPass:  os.Getenv("REDIS_Pass"),
		ServerHost: host,
		ServerPort: port,
	}

	return AppConfig
}

func (c *Config) ServerAddr() string {
	return c.ServerHost + ":" + c.ServerPort
}
