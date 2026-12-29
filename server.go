package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"github.com/Em1rGuven/ticketBooking/booking-service/database"
	"github.com/Em1rGuven/ticketBooking/booking-service/rooms"
	booking "github.com/Em1rGuven/ticketBooking/booking-service/service"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

var JWT_SECRET []byte

func init() {
	_ = godotenv.Load(".env")
	JWT_SECRET = []byte(os.Getenv("JWT_SECRET"))
	if len(JWT_SECRET) == 0 {
		log.Fatal("jwt_secret is empty")
	}
}

func NewServer(dc *database.DatabaseContainer) *Server {
	grpcServer := grpc.NewServer()
	manager, err := rooms.NewManager(dc)
	if err != nil {
		log.Fatal(err)
	}
	bookingService := &BookingService{
		manager: manager,
	}

	booking.RegisterBookingServiceServer(grpcServer, bookingService)
	return &Server{
		grpcServer: grpcServer,
	}
}

func (s *Server) Listen(port int) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Booking-Service Started!")
	if err := s.grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
