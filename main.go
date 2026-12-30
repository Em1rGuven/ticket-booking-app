package main

import (
	"log"
	"os"

	"github.com/Em1rGuven/ticketBooking/user-service/database"
	"github.com/Em1rGuven/ticketBooking/user-service/handlers"
	"github.com/gofiber/fiber/v2"
)

type Server struct {
	app       *fiber.App
	container *handlers.HandlerContainer
}

func main() {
	db, err := database.NewDatabaseContainer(os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal(err)
	}
	server := NewServer(db)
	server.Listen(7071)
}
