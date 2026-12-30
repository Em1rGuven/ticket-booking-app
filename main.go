package main

import (
	"context"

	"github.com/gofiber/fiber/v2"
)

const PORT int32 = 7070

type Payment interface {
	Pay(context.Context) error
}

type Server struct {
	app     *fiber.App
	payment Payment
}

func main() {
	server := NewServer()
	server.Listen(PORT)
}
