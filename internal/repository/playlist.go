package repository

import (
	"encoding/json"
	"time"

	"github.com/muhammadidrusalawi/soundtify/internal/model"
	"github.com/muhammadidrusalawi/soundtify/provider/cache"
	"gorm.io/gorm"
)

type PlaylistRepository interface {
	FindByID(userID, id string) (*model.Playlist, error)
	FindAll(userID string) ([]*model.Playlist, error)
	Create(userID string, address *model.Playlist) error
	Update(userID string, address *model.Playlist) error
	Delete(userID, id string) error
	AddSong(userID string, song *model.PlaylistSong) error
}

type playlistRepository struct {
	db *gorm.DB
}

func NewPlaylistRepository(db *gorm.DB) PlaylistRepository {
	return &playlistRepository{db: db}
}

func (r *playlistRepository) cacheGet(key string, dest interface{}) bool {
	val, err := cache.Client.Get(cache.Ctx, key).Result()
	if err == nil {
		json.Unmarshal([]byte(val), dest)
		return true
	}
	return false
}

func (r *playlistRepository) cacheSet(key string, value interface{}, ttl time.Duration) {
	b, _ := json.Marshal(value)
	cache.Client.Set(cache.Ctx, key, b, ttl)
}

func (r *playlistRepository) cacheDel(keys ...string) {
	cache.Client.Del(cache.Ctx, keys...)
}

func (r *playlistRepository) FindByID(userID, id string) (*model.Playlist, error) {
	cacheKey := "playlist:id:" + userID + ":" + id
	var playlist model.Playlist

	if r.cacheGet(cacheKey, &playlist) {
		return &playlist, nil
	}

	if err := r.db.
		Preload("Songs").
		Where("id = ? AND user_id = ?", id, userID).
		First(&playlist).Error; err != nil {
		return nil, err
	}

	r.cacheSet(cacheKey, playlist, 10*time.Minute)

	return &playlist, nil
}

func (r *playlistRepository) FindAll(userID string) ([]*model.Playlist, error) {
	cacheKey := "playlist:all:" + userID
	var playlists []*model.Playlist

	if r.cacheGet(cacheKey, &playlists) {
		return playlists, nil
	}

	if err := r.db.
		Where("user_id = ?", userID).
		Find(&playlists).Error; err != nil {
		return nil, err
	}

	r.cacheSet(cacheKey, playlists, 10*time.Minute)

	return playlists, nil
}

func (r *playlistRepository) Create(userID string, playlist *model.Playlist) error {
	playlist.UserID = userID

	if err := r.db.Create(playlist).Error; err != nil {
		return err
	}

	r.cacheDel("playlist:all:" + userID)

	return nil
}

func (r *playlistRepository) Update(userID string, playlist *model.Playlist) error {
	if err := r.db.
		Where("id = ? AND user_id = ?", playlist.ID, userID).
		Updates(playlist).Error; err != nil {
		return err
	}

	r.cacheDel(
		"playlist:all:"+userID,
		"playlist:id:"+userID+":"+playlist.ID,
	)

	return nil
}

func (r *playlistRepository) Delete(userID, id string) error {
	if err := r.db.
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&model.Playlist{}).Error; err != nil {
		return err
	}

	r.cacheDel(
		"playlist:all:"+userID,
		"playlist:id:"+userID+":"+id,
	)

	return nil
}

func (r *playlistRepository) AddSong(userID string, song *model.PlaylistSong) error {
	if err := r.db.Create(song).Error; err != nil {
		return err
	}

	r.cacheDel(
		"playlist:all:"+userID,
		"playlist:id:"+userID+":"+song.PlaylistID,
	)

	return nil
}
