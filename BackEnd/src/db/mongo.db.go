package db

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var DB *mongo.Database

func ConnectDB() {
	_ = godotenv.Load()

	mongoURI := os.Getenv("mongo_URL")
	dbNAME := os.Getenv("DB_NAME")

	if mongoURI == "" || dbNAME == "" {
		log.Fatal("DB credintials are Missing")
	}

	clientOptions := options.Client().ApplyURI(mongoURI)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(clientOptions)
	if err != nil {
		log.Fatal("Cannot connect to the MongoDB : ", err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Ping to mongo failed : ", err)
	}

	fmt.Println("Connected to MongoDB")
	DB = client.Database(dbNAME)

}

func GetCollection(name string) *mongo.Collection {
	return DB.Collection(name)
}
