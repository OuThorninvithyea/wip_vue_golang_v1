package userpage

import (
	"backend/store"
	"github.com/gofiber/fiber/v3"
)

func GetUserPage(c fiber.Ctx) error {
	return c.JSON(store.UserPageData)
}
