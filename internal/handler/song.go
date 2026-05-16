package handler

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/muhammadidrusalawi/soundtify/internal/helper"
	"github.com/muhammadidrusalawi/soundtify/internal/service"
)

func SearchSongHandler(c *fiber.Ctx) error {
	query := strings.TrimSpace(c.Query("q"))

	if query == "" {
		return fiber.NewError(fiber.StatusBadRequest, "query parameter is required")
	}

	songs, err := service.SearchSong(query)
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(helper.ApiSuccess("Success", songs))
}

func GetPodcastsHandler(c *fiber.Ctx) error {
	songs, err := service.GetPodcasts()
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusOK).JSON(helper.ApiSuccess("Success", songs))
}
