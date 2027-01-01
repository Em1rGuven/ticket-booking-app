package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Em1rGuven/ticketBooking/booking-service/database"
	"github.com/Em1rGuven/ticketBooking/booking-service/payment"
	"github.com/Em1rGuven/ticketBooking/booking-service/rooms"
	booking "github.com/Em1rGuven/ticketBooking/booking-service/service"
	"google.golang.org/grpc"
)

type Server struct {
	grpcServer *grpc.Server
}

type BookingService struct {
	booking.UnimplementedBookingServiceServer
	manager *rooms.Manager
}

func main() {
	dc, err := database.NewDatabaseContainer(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	pc := payment.NewPaymentContainer(os.Getenv("PAYMENT_SERVICE_BASE_URL"))
	server := NewServer(dc, pc)
	go server.Listen(50051)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	stop()
	log.Println("Graceful Shutdown started!")
	done := make(chan struct{})
	go func() {
		server.grpcServer.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(8 * time.Second):
		server.grpcServer.Stop()
	}
	dc.Stop()
}
