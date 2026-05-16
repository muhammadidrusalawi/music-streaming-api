package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/muhammadidrusalawi/soundtify/internal/helper"
	"github.com/muhammadidrusalawi/soundtify/internal/request"
	"github.com/muhammadidrusalawi/soundtify/internal/response"
	"github.com/muhammadidrusalawi/soundtify/internal/service"
)

func RegisterHandler(c *fiber.Ctx) error {
	var req request.AuthRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(helper.ApiError("Invalid JSON"))
	}

	if err := helper.ValidateStruct(req); err != "" {
		return c.Status(fiber.StatusBadRequest).JSON(helper.ApiError(err))
	}

	user, token, err := service.RegisterUser(req)

	if err != nil {
		return err
	}

	res := response.AuthResponse{
		User: response.UserResponse{
			ID:       user.ID,
			Username: user.Username,
		},
		Token: token,
	}

	return c.Status(fiber.StatusOK).JSON(helper.ApiSuccess("User registered successfully", res))
}

func LoginHandler(c *fiber.Ctx) error {
	var req request.AuthRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(helper.ApiError("Invalid JSON"))
	}

	if err := helper.ValidateStruct(req); err != "" {
		return c.Status(fiber.StatusBadRequest).JSON(helper.ApiError(err))
	}

	user, token, err := service.LoginUser(req)

	if err != nil {
		return err
	}

	res := response.AuthResponse{
		User: response.UserResponse{
			ID:       user.ID,
			Username: user.Username,
		},
		Token: token,
	}

	return c.Status(fiber.StatusOK).JSON(helper.ApiSuccess("User logged in successfully", res))
}

func GetProfileHandler(c *fiber.Ctx) error {
	claims := c.Locals("claims").(jwt.MapClaims)
	userID := claims["user_id"].(string)

	user, err := service.GetUser(userID)
	if err != nil {
		return err
	}

	res := response.UserResponse{
		ID:        userID,
		Username:  user.Username,
		CreatedAt: &user.CreatedAt,
		UpdatedAt: &user.UpdatedAt,
	}

	return c.Status(fiber.StatusOK).JSON(helper.ApiSuccess("User profile retrieved successfully", res))
}

func LogoutHandler(c *fiber.Ctx) error {
	tokenVal := c.Locals("token")
	token := tokenVal.(string)

	if err := service.LogoutUser(token); err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(helper.ApiSuccess("User logout successfully", nil))
}
