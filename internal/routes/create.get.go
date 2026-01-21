package routes

import (
	"os"

	"github.com/gofiber/fiber/v2"
)

func HandleGet(ctx *fiber.Ctx) error {
	base := os.Getenv("BASE_URL")
	return ctx.Render("index", fiber.Map{
		"Base": base,
	})
}
