package discussionposts

import (
	"github.com/gofiber/fiber/v3"
	"backend/store"
)

func GetDiscussionPosts(c fiber.Ctx) error {
	return c.JSON(store.PostPageData)
}
