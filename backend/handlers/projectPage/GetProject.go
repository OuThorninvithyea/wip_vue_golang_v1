package projectpage

import (
	"backend/store"
	"github.com/gofiber/fiber/v3"
)

func GetProjectPage(c fiber.Ctx) error {
	return c.JSON(store.ProjectPostData)
}
