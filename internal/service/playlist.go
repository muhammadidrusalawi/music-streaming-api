package service

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/muhammadidrusalawi/soundtify/internal/model"
	"github.com/muhammadidrusalawi/soundtify/internal/repository"
	"github.com/muhammadidrusalawi/soundtify/internal/request"
	"github.com/muhammadidrusalawi/soundtify/provider/database"
)

func GetAllPlaylists(userID string) []*model.Playlist {
	playlistRepo := repository.NewPlaylistRepository(database.DB)

	playlists, err := playlistRepo.FindAll(userID)
	if err != nil {
		return []*model.Playlist{}
	}
	return playlists
}

func GetPlaylistByID(userID, id string) (*model.Playlist, error) {
	playlistRepo := repository.NewPlaylistRepository(database.DB)

	playlist, err := playlistRepo.FindByID(userID, id)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusNotFound, "Playlist not found")
	}

	return playlist, nil
}

func CreatePlaylist(userID string, req request.CreatePlaylistRequest) (*model.Playlist, error) {
	playlistRepo := repository.NewPlaylistRepository(database.DB)

	playlist := &model.Playlist{
		UserID: userID,
		Name:   req.Name,
	}

	if err := playlistRepo.Create(userID, playlist); err != nil {
		return nil, err
	}

	return playlist, nil
}

func UpdatePlaylist(userID, id string, req request.UpdatePlaylistRequest) (*model.Playlist, error) {
	playlistRepo := repository.NewPlaylistRepository(database.DB)

	playlist, err := playlistRepo.FindByID(userID, id)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusNotFound, "Playlist not found")
	}

	if req.Name != nil {
		playlist.Name = *req.Name
	}

	if err := playlistRepo.Update(userID, playlist); err != nil {
		return nil, err
	}

	return playlist, nil
}

func DeletePlaylist(userID, id string) error {
	playlistRepo := repository.NewPlaylistRepository(database.DB)

	_, err := playlistRepo.FindByID(userID, id)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Playlist not found")
	}

	if err := playlistRepo.Delete(userID, id); err != nil {
		return err
	}

	return nil
}

func AddSongToPlaylist(userID, playlistID string, req request.AddSongToPlaylistRequest) error {
	playlistRepo := repository.NewPlaylistRepository(database.DB)

	_, err := playlistRepo.FindByID(userID, playlistID)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Playlist not found")
	}

	song := model.PlaylistSong{
		PlaylistID: playlistID,
		YoutubeID:  req.YoutubeID,
		Title:      req.Title,
		Artist:     req.Artist,
		AddedAt:    time.Now(),
	}

	if err := playlistRepo.AddSong(userID, &song); err != nil {
		return err
	}

	return nil
}
