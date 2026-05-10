package homepage

import (
	"backend/store"
	"github.com/gofiber/fiber/v3"
)

func GetPosts(c fiber.Ctx) error {
	return c.JSON(store.PostsData)
}


