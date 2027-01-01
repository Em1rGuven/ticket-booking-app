package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Em1rGuven/ticketBooking/user-service/database"
	"github.com/Em1rGuven/ticketBooking/user-service/handlers"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func init() {
	_ = godotenv.Load(".env")
	handlers.JWT_SECRET = []byte(os.Getenv("JWT_SECRET"))
	if len(handlers.JWT_SECRET) == 0 {
		log.Fatal("JWT_SECRET is empty")
	}
}

func NewServer(db *database.DatabaseContainer) *Server {
	server := &Server{
		app: fiber.New(fiber.Config{
			Network: fiber.NetworkTCP,
		}),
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

func (s *Server) Listen(port int32) {
	if err := s.app.Listen(fmt.Sprintf(":%v", port)); err != nil {
		log.Fatal(err)
	}
}
