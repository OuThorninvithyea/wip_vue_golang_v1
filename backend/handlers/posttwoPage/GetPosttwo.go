package posttwopage

import (
	"backend/store"
	"github.com/gofiber/fiber/v3"
)

func GetPosttwoPage(c fiber.Ctx) error {
	return c.JSON(store.PosttwoPageData)
}
