package main

import (
	"log"
	"os"
	"todo/src"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		println("Could not load env : ", err)
	}

	port := os.Getenv("Server_Port")
	port = ":" + port
	log.Println(port)

	app := src.SetupApp()
	println("Server Started")
	app.Listen("127.0.0.1:3000")
}
