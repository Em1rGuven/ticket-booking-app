package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/Em1rGuven/ticketBooking/payment-service/payment"
	"github.com/gofiber/fiber/v2"
)

func NewServer() *Server {
	app := fiber.New(fiber.Config{
		Network: fiber.NetworkTCP,
	})
	payment := payment.NewPaymentContainer()
	server := &Server{app: app, payment: payment}
	server.Routes()

	return server
}

func (s *Server) Routes() {
	s.app.Get("/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"data": "pong"})
	})
	s.app.Post("/pay", s.handlePay)
}

func (s *Server) handlePay(c *fiber.Ctx) error {
	err := s.payment.Pay(c.UserContext())
	if err != nil {
		if errors.Is(err, payment.ErrPaymentFailed) {
			return c.Status(fiber.StatusPaymentRequired).JSON(fiber.Map{"status": "failed"})
		}
		return c.Status(fiber.StatusRequestTimeout).JSON(fiber.Map{"status": "cancelled"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "success"})
}

func (s *Server) Listen(port int32) {
	if err := s.app.Listen(fmt.Sprintf(":%v", port)); err != nil {
		log.Println(err)
		return
	}
}
