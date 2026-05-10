package morepage

import (
	"backend/store"
	"github.com/gofiber/fiber/v3"
)

func GetMorePage(c fiber.Ctx) error {
	return c.JSON(store.MoreData)
}
