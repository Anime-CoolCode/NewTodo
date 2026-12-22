package middleware

import (
	"github.com/gofiber/fiber/v3"
)

type request struct {
	UserId    string `json:"userid"`
	SessionId string `json:"sessionid"`
}

func AuthMiddleware(c fiber.Ctx) error {

	return c.Next()

}
