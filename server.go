package main

import (
	"fmt"

	"github.com/Em1rGuven/ticketBooking/user-service/database"
	"github.com/Em1rGuven/ticketBooking/user-service/handlers"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func init() {
	_ = godotenv.Load(".env")
}

func NewServer(db *database.DatabaseContainer) *Server {
	server := &Server{
		app:       fiber.New(),
		container: handlers.NewHandlerContainer(db),
	}
	server.Routes()
	return server
}

func (s *Server) Routes() {
	s.app.Get("/ping", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"msg": "pong"}) })
	s.app.Post("/login", s.container.Login)
	s.app.Post("/register", s.container.Register)
}

func (s *Server) Listen(port int) {
	if err := s.app.Listen(fmt.Sprintf(":%v", port)); err != nil {
		return
	}
}
