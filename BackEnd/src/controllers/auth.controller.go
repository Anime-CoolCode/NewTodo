package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"
	"todo/src/db"
	"todo/src/models"

	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

type request struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	SessionId string `json:"sessionid"`
}

func RegisterUser(c fiber.Ctx) error {

	var body request

	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse request",
		})
	}

	var existinguser models.User
	err := db.DB.Collection("users").FindOne(c.Context(), bson.M{"email": body.Email}).Decode(&existinguser)
	if err == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "User already exists",
		})
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Database error",
		})
	}
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(body.Password), 14)

	userDoc := bson.M{
		"email":    body.Email,
		"password": string(hashedPassword),
	}

	_, err = db.DB.Collection("users").InsertOne(c.Context(), userDoc)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "cannot create user",
		})
	}

	return c.JSON(fiber.Map{"message": "user registered successfully"})
}

func Login(c fiber.Ctx) error {

	var body request
	expTime := time.Hour * 24

	// parsing the request
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse request",
		})
	}

	// gets the user's credentials from mongodb
	var user models.User
	err := db.DB.Collection("users").FindOne(c.Context(), bson.M{"email": body.Email}).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid credentials 0",
		})
	}

	// Checks if the user is already logged in and no more session id need to be formed
	redisUserBool, redisUserId := db.RedisIsSessioidValid(c, body.SessionId)
	if redisUserBool && redisUserId == user.Id.Hex() {
		return c.JSON(fiber.Map{
			"message":   "user already logged in",
			"sessionid": body.SessionId,
		})
	}

	// checks the password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid credentials",
		})
	}

	// creating a random secure sessionid
	bytes := make([]byte, 32)

	if _, err := rand.Read(bytes); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "could not generate session ID",
		})
	}

	sessionId := hex.EncodeToString(bytes)

	// adding session id to Redis
	db.RedisAddSessionId(c, user.Id.Hex(), expTime, sessionId)

	// returning session id and confirmation
	return c.JSON(fiber.Map{
		"message":   "user succesfully logged in",
		"sessionid": sessionId,
	})

}

func Logout(c fiber.Ctx) error {
	sessionId := c.Locals("sessionid").(string)

	println("Session ID : ", sessionId)

	err := db.RedisRemoveSession(c, sessionId)
	if err != redis.Nil && err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "could not logout due to internal error",
		})
	}

	return c.JSON(fiber.Map{"message": "Logged out succesfully"})
}

func HealthCheck(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "health Ok",
	})
}

func LoggedInCheck(c fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "If you are seeing this sessionID is valid",
	})
}
