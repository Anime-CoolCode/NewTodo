package middleware

import (
	"log"
	"todo/src/db"

	"github.com/gofiber/fiber/v3"
)

func AuthMiddleware(c fiber.Ctx) error {
	type request struct {
		SessionId string `json:"sessionid"`
	}

	var body request

	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cannot parse Request",
		})
	}

	userValid, message := db.RedisIsSessioidValid(c, body.SessionId)
	if !userValid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": message,
		})
	}

	c.Locals("userid", message)

	log.Println("\t\tSession ID :\t", message, "\n\t\tUser ID : \t", message)

	c.Locals("sessionid", body.SessionId)
	return c.Next()

}
