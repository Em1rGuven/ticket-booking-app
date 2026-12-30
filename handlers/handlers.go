package handlers

import (
	"context"

	"github.com/Em1rGuven/ticketBooking/user-service/errs"
	"github.com/Em1rGuven/ticketBooking/user-service/types"
	"github.com/gofiber/fiber/v2"
)

var JWT_SECRET []byte

type Storage interface {
	Login(ctx context.Context, username, password string) (*types.User, error)
	Register(ctx context.Context, username, password string) (*types.User, error)
}

type HandlerContainer struct {
	storage Storage
}

func NewHandlerContainer(storage Storage) *HandlerContainer {
	return &HandlerContainer{
		storage: storage,
	}
}

func (h *HandlerContainer) Login(c *fiber.Ctx) error {
	var req types.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"err": err.Error(),
		})
	} else if req.Username == "" || req.Password == "" {
		return c.Status(400).JSON(fiber.Map{
			"err": errs.InvalidInput.Error(),
		})
	}

	user, err := h.storage.Login(c.UserContext(), req.Username, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"err": err.Error(),
		})
	}

	token, err := CreateToken(user.UserID, user.IsAdmin)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"err": err.Error(),
		})
	}
	return c.JSON(types.ServerResponse{
		JWT: token,
	})
}

func (h *HandlerContainer) Register(c *fiber.Ctx) error {
	var req types.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"err": err.Error(),
		})
	} else if req.Username == "" || req.Password == "" {
		return c.Status(400).JSON(fiber.Map{
			"err": errs.InvalidInput.Error(),
		})
	}

	user, err := h.storage.Register(c.UserContext(), req.Username, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"err": err.Error(),
		})
	}

	token, err := CreateToken(user.UserID, user.IsAdmin)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"err": err.Error(),
		})
	}
	return c.JSON(types.ServerResponse{
		JWT: token,
	})
}
