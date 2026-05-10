package unansweredpage

import (
	"backend/store"
	"github.com/gofiber/fiber/v3"
)

func GetUnansweredPage(c fiber.Ctx) error{
	return c.JSON(store.UnansweredPostData)

}