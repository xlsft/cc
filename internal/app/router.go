package app

import (
	"github.com/gofiber/fiber/v2"
	"github.com/xlsft/cc/internal/routes"
	routesCodeParam "github.com/xlsft/cc/internal/routes/_code"
	routesApiCreate "github.com/xlsft/cc/internal/routes/api/create"
)

func DefineRouter(app *fiber.App) {
	app.Get("/", routes.HandleGet)
	app.Get("/:code", routesCodeParam.HandleGet)

	api := app.Group("/api")
	api.Post("/create", routesApiCreate.HandlePost)

	app.Use(func(c *fiber.Ctx) error {
		return c.SendStatus(404)
	})
}
