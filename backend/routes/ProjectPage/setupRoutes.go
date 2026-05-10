package projectpage

import (
	"backend/handlers/projectPage"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/project", projectpage.GetProjectPage)
}
