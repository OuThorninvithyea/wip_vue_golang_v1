package joinpage

import (
	"backend/store"
	"github.com/gofiber/fiber/v3"
)

func GetJoinLeft(c fiber.Ctx) error {
	return c.JSON(store.JoinPageLeftData)
}

