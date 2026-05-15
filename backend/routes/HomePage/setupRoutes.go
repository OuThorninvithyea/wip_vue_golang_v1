package homepage

import (
	"backend/handlers/homePage"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/getPosts", homepage.GetPosts)
}