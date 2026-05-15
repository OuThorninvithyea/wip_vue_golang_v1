package sidebar

import (
	"github.com/gofiber/fiber/v3"
	"backend/store"
)

func GetPostRightSidebar(c fiber.Ctx) error {
	return c.JSON( fiber.Map {
		"ad": store.AdSidebarData,
		"streak": store.StreakSidebarData,
		"newProject": store.NewProjectSidebarData,
	})
}