package popularpage

import (
	"backend/store"
	"github.com/gofiber/fiber/v3"
)

func GetPopularPage(c fiber.Ctx) error {
	return c.JSON(store.PopularPostPageData)
}
