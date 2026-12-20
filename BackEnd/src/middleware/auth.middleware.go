package middleware

import (
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt"
)

var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

func AuthMiddleware(c fiber.Ctx) error {
	tokenstring := c.Cookies("jwt")

	// checking if the token String is empty or not
	if tokenstring == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	token, err := jwt.Parse(tokenstring, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	// if tokenstring is non-parsable or the token is invalid, the user is not the right one i tell ya
	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	claims := token.Claims.(jwt.MapClaims)

	if claims["exp"].(float64) < float64(time.Now().Unix()) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Token expired",
		})
	}

	c.Locals("userId", claims["userId"])

	return c.Next()

}
