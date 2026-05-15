package userpage

import (
	"backend/handlers/userPage"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/user", userpage.GetUserPage)
}
