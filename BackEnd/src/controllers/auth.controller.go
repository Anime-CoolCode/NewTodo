package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"
	"todo/src/db"
	"todo/src/models"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

type request struct {
	Email    string `json:"email"`
	Password string `json:"password"`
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

	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse request",
		})
	}

	var user models.User
	err := db.DB.Collection("users").FindOne(c.Context(), bson.M{"email": body.Email}).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid credentials 0",
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid credentials",
		})
	}

	bytes := make([]byte, 32)

	if _, err := rand.Read(bytes); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "could not generate session ID",
		})
	}

	sessionId := hex.EncodeToString(bytes)

	db.RedisAddSessionId(c, user.Id.Hex(), expTime, sessionId)

	return c.JSON(fiber.Map{"message": "User succesfully logged in"})

}

func Logout(c fiber.Ctx) eror {

	return c.JSON(fiber.Map{"message": "Logged out succesfully"})
}

func HealthCheck(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "health Ok",
	})
}
