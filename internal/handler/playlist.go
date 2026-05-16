package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/muhammadidrusalawi/soundtify/internal/helper"
	"github.com/muhammadidrusalawi/soundtify/internal/request"
	"github.com/muhammadidrusalawi/soundtify/internal/response"
	"github.com/muhammadidrusalawi/soundtify/internal/service"
)

func GetAllPlaylistsHandler(c *fiber.Ctx) error {
	claims := c.Locals("claims").(jwt.MapClaims)
	userID := claims["user_id"].(string)

	playlists := service.GetAllPlaylists(userID)

	var result []response.PlaylistResponse

	for _, addr := range playlists {
		result = append(result, response.PlaylistResponse{
			ID:   addr.ID,
			Name: addr.Name,
		})
	}

	return c.Status(fiber.StatusOK).JSON(helper.ApiSuccess("Playlists data successfully retrieved", result))
}

func GetPlaylistByIDHandler(c *fiber.Ctx) error {
	claims := c.Locals("claims").(jwt.MapClaims)
	userID := claims["user_id"].(string)
	id := c.Params("id")

	playlist, err := service.GetPlaylistByID(userID, id)

	if err != nil {
		return err
	}

	songs := make([]response.PlaylistSongResponse, 0)
	for _, s := range playlist.Songs {
		songs = append(songs, response.PlaylistSongResponse{
			ID:        s.ID,
			Title:     s.Title,
			Artist:    s.Artist,
			YoutubeID: s.YoutubeID,
			AddedAt:   &s.AddedAt,
		})
	}

	res := response.PlaylistResponse{
		ID:        playlist.ID,
		Name:      playlist.Name,
		Songs:     songs,
		CreatedAt: &playlist.CreatedAt,
		UpdatedAt: &playlist.UpdatedAt,
	}

	return c.Status(fiber.StatusOK).JSON(helper.ApiSuccess("Playlist detail successfully retrieved", res))
}

func CreatePlaylistHandler(c *fiber.Ctx) error {
	claims := c.Locals("claims").(jwt.MapClaims)
	userID := claims["user_id"].(string)
	var req request.CreatePlaylistRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(helper.ApiError("Invalid JSON"))
	}

	if err := helper.ValidateStruct(req); err != "" {
		return c.Status(fiber.StatusBadRequest).
			JSON(helper.ApiError(err))
	}

	playlist, err := service.CreatePlaylist(userID, req)
	if err != nil {
		return err
	}

	res := response.PlaylistResponse{
		ID:        playlist.ID,
		Name:      playlist.Name,
		CreatedAt: &playlist.CreatedAt,
		UpdatedAt: &playlist.UpdatedAt,
	}

	return c.Status(fiber.StatusCreated).JSON(helper.ApiSuccess("Playlist created", res))
}

func UpdatePlaylistHandler(c *fiber.Ctx) error {
	claims := c.Locals("claims").(jwt.MapClaims)
	userID := claims["user_id"].(string)
	id := c.Params("id")
	var req request.UpdatePlaylistRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(helper.ApiError("Invalid JSON"))
	}

	if err := helper.ValidateStruct(req); err != "" {
		return c.Status(fiber.StatusBadRequest).
			JSON(helper.ApiError(err))
	}

	playlist, err := service.UpdatePlaylist(userID, id, req)
	if err != nil {
		return err
	}

	res := response.PlaylistResponse{
		ID:        playlist.ID,
		Name:      playlist.Name,
		CreatedAt: &playlist.CreatedAt,
		UpdatedAt: &playlist.UpdatedAt,
	}

	return c.Status(fiber.StatusOK).JSON(helper.ApiSuccess("Playlist updated", res))
}

func DeletePlaylistHandler(c *fiber.Ctx) error {
	claims := c.Locals("claims").(jwt.MapClaims)
	userID := claims["user_id"].(string)
	id := c.Params("id")

	if err := service.DeletePlaylist(userID, id); err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(helper.ApiSuccess("Playlist deleted successfully", nil))
}

func AddSongToPlaylistHandler(c *fiber.Ctx) error {
	claims := c.Locals("claims").(jwt.MapClaims)
	userID := claims["user_id"].(string)
	playlistID := c.Params("id")

	var req request.AddSongToPlaylistRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(helper.ApiError("Invalid JSON"))
	}

	if err := helper.ValidateStruct(req); err != "" {
		return c.Status(fiber.StatusBadRequest).
			JSON(helper.ApiError(err))
	}

	err := service.AddSongToPlaylist(userID, playlistID, req)
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(helper.ApiSuccess("Song added to playlist", nil))
}
