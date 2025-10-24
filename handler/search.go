package handler

import (
	"github.com/Innoractive/chippiphone/entity"
	"github.com/Innoractive/chippiphone/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type SearchHandler struct{}

// Perform Search and output partial HTML (display result in table form).
// This output is used by HTMX to embed in parent page.
func (h *SearchHandler) Index(c *fiber.Ctx) error {
	searchService := service.SearchService{}

	// Get selected business types from cookie
	// Expecting JSON array of strings
	cookie := c.Cookies("selected_types", "[]")
	businessTypes := []string{}
	decodeFunc := c.App().Config().JSONDecoder
	if err := decodeFunc([]byte(cookie), &businessTypes); err != nil {
		log.Warnf("Unable to decode business types cookie: %v", err)
	}

	log.Infof("Searching query: %v", c.Query("query"))
	businesses, err := searchService.Search(c.Query("query"), businessTypes)
	if err != nil {
		log.Warnf("Unable to perform search: %v", err)
		return c.Render("result", fiber.Map{
			"businesses": []entity.Business{},
		})
	}

	log.Infof("Found %d businesses", len(businesses))
	return c.Render("result", fiber.Map{
		"Businesses": businesses,
	})
}
