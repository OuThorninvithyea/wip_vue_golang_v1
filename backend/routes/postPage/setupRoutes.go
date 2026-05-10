package postpage

import (
	"backend/handlers/postPage"

	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/getDiscussionPosts", discussionposts.GetDiscussionPosts)
}
