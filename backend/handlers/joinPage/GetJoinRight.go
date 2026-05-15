package joinpage

import (
	"backend/store"
	"github.com/gofiber/fiber/v3"
)

func GetJoinRight(c fiber.Ctx) error {
	return c.JSON(store.JoinPageRightData)
}
