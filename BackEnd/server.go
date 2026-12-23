package main

import (
	"log"
	"todo/src"
	"todo/src/config"
)

func main() {
	cfg := config.LoadConfig()
	addr := cfg.ServerAddr()

	log.Println("Server address:", addr)

	app := src.SetupApp()

	println("Server Started")

	app.Listen(addr)
}
