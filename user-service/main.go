package main

import (
	"log"
	"os"

	"github.com/Em1rGuven/ticketBooking/user-service/database"
	"github.com/Em1rGuven/ticketBooking/user-service/handlers"
	"github.com/gofiber/fiber/v2"
)

const PORT int32 = 7071

type Server struct {
	app       *fiber.App
	container *handlers.HandlerContainer
}

func main() {
	db, err := database.NewDatabaseContainer(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	server := NewServer(db)
	server.Listen(PORT)
}
