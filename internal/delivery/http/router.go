package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/tablelink/backend/internal/delivery/http/handler"
)

func NewRouter(
	ingredientHandler *handler.IngredientHandler,
	itemHandler *handler.ItemHandler,
) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Content-Type,Authorization",
	}))

	api := app.Group("/api/v1")

	// Health
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Ingredients
	ing := api.Group("/ingredients")
	ing.Get("/", ingredientHandler.GetAll)
	ing.Get("/:id", ingredientHandler.GetByID)
	ing.Post("/", ingredientHandler.Create)
	ing.Put("/:id", ingredientHandler.Update)
	ing.Delete("/:id", ingredientHandler.Delete)

	// Items
	itm := api.Group("/items")
	itm.Get("/", itemHandler.GetAll)
	itm.Get("/:id", itemHandler.GetByID)
	itm.Post("/", itemHandler.Create)
	itm.Put("/:id", itemHandler.Update)
	itm.Delete("/:id", itemHandler.Delete)

	return app
}
