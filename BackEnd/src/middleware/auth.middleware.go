package middleware

import (
	"fmt"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt"
)

func AuthMiddleware(c fiber.Ctx) error {
	tokenstring := c.Cookies("jwt")
	fmt.Println("\t\t\t..", tokenstring)

	// checking if the token String is empty or not
	if tokenstring == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized_00",
		})
	}

	jwtSecret := []byte(os.Getenv("JWT_SECRET"))

	token, err := jwt.Parse(tokenstring, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fiber.ErrUnauthorized
		}
		return jwtSecret, nil
	})

	// if tokenstring is non-parsable or the token is invalid, the user is not the right one i tell ya
	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized_0",
		})
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized_1",
		})
	}

	exp, ok := claims["exp"].(float64)
	if !ok || exp < float64(time.Now().Unix()) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Token expired",
		})
	}

	c.Locals("userId", claims["userId"])

	return c.Next()

}
