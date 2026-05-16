package service

import (
	"github.com/gofiber/fiber/v2"
	"github.com/muhammadidrusalawi/soundtify/internal/model"
	"github.com/muhammadidrusalawi/soundtify/internal/repository"
	"github.com/muhammadidrusalawi/soundtify/internal/request"
	"github.com/muhammadidrusalawi/soundtify/provider/auth"
	"github.com/muhammadidrusalawi/soundtify/provider/database"
	"golang.org/x/crypto/bcrypt"
)

func RegisterUser(req request.AuthRequest) (*model.User, string, error) {
	userRepo := repository.NewUserRepository(database.DB)

	userExist, err := userRepo.FindByUsername(req.Username)
	if err == nil && userExist != nil {
		return nil, "", fiber.NewError(fiber.StatusConflict, "Username already exists")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	newUser := &model.User{
		Username: req.Username,
		Password: string(hashed),
	}

	if err := userRepo.Create(newUser); err != nil {
		return nil, "", err
	}

	token, err := auth.GenerateToken(newUser.ID)
	if err != nil {
		return nil, "", err
	}

	newUser.Password = ""

	return newUser, token, nil
}

func LoginUser(req request.AuthRequest) (*model.User, string, error) {
	userRepo := repository.NewUserRepository(database.DB)
	user, err := userRepo.FindByUsername(req.Username)
	if err != nil {
		return nil, "", fiber.NewError(fiber.StatusBadRequest, "Username or password is incorrect")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, "", fiber.NewError(fiber.StatusBadRequest, "Username or password is incorrect")
	}

	token, err := auth.GenerateToken(user.ID)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func GetUser(userID string) (*model.User, error) {
	userRepo := repository.NewUserRepository(database.DB)
	user, err := userRepo.FindByID(userID)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusNotFound, "User not found")
	}

	return user, nil
}

func LogoutUser(token string) error {
	return auth.RevokeToken(token)
}
