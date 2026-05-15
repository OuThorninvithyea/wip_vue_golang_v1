package loginpage

import (
	"backend/handlers/loginPage"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/login", loginpage.GetLogin)
}