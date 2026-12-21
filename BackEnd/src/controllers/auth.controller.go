package controllers

import (
	"os"
	"time"
	"todo/src/db"
	"todo/src/models"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

var jwt_secret = []byte(os.Getenv("JWT_SECRET"))

func RegisterUser(c fiber.Ctx) error {
	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	var body request

	if err := c.Bind().Body(body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse request",
		})
	}

	var existinguser models.User
	err := db.DB.Collection("users").FindOne(c.Context(), bson.M{"email": body.Email}).Decode(&existinguser)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "User already exists",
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
	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	var body request

	if err := c.Bind().Body(body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse request",
		})
	}

	var user models.User
	err := db.DB.Collection("users").FindOne(c.Context(), bson.M{"email": body.Email}).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid credentials",
		})
	}
	newPassword, _ := bcrypt.GenerateFromPassword([]byte(body.Password), 14)

	oldPassword := []byte(user.Password)

	if err := bcrypt.CompareHashAndPassword(newPassword, oldPassword); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid credentials",
		})
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user": user.Email,
		"exp":  time.Now().Add(time.Hour * 24).Unix(),
	})

	t, err := token.SignedString(jwt_secret)

	c.Cookie(&fiber.Cookie{
		Name:     "jwt",
		Value:    t,
		Expires:  time.Now().Add(time.Hour * 24),
		HTTPOnly: true,
	})

	return c.JSON(fiber.Map{"message": "User succesfully logged in"})

}

func Logout(c fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     "jwt",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HTTPOnly: true,
	})

	return c.JSON(fiber.Map{"message": "Logged out succesfully"})
}

func HealthCheck(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "health Ok",
	})
}
