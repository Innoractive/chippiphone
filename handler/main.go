package handler

import "github.com/gofiber/fiber/v2"

// Show landing page with search form.
func MainHandler(c *fiber.Ctx) error {
	return c.Render("index", fiber.Map{}, "_layout")
}
