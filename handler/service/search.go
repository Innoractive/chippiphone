package service

import (
	"github.com/Innoractive/chippiphone/entity"
	"github.com/Innoractive/chippiphone/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

// Common business search function used by both “DownloadHandler“ and “SearchHandler“
func SearchBusinesses(c *fiber.Ctx) ([]entity.Business, error) {
	area := c.Params("area", "")
	if area == "" {
		area = c.Query("area", "")
	}

	// Get selected business types from cookie
	// Expecting JSON array of strings
	cookie := c.Cookies("selected_types", "[]")
	businessTypes := []string{}
	decodeFunc := c.App().Config().JSONDecoder
	if err := decodeFunc([]byte(cookie), &businessTypes); err != nil {
		log.Warnf("Unable to decode business types cookie: %v", err)
	}

	log.Infof("Searching %v", area)
	searchService := service.SearchService{}
	businesses, err := searchService.Search(area, businessTypes)
	if err != nil {
		return nil, err
	}

	log.Infof("Found %d businesses", len(businesses))
	return businesses, nil
}
