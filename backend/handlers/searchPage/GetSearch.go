package searchpage

import (
	"backend/store"
	"github.com/gofiber/fiber/v3"
)

func GetSearchPage(c fiber.Ctx) error {
	return c.JSON(store.SearchPageData)
}
