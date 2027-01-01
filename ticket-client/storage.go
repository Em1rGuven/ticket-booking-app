package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	defaultUserServiceURL     string
	defaultBookingServiceAddr string
	defaultBookingUseTLS      bool
)

type localStore struct {
	mu          sync.Mutex
	ticketsPath string
}

func newLocalStore() *localStore {
	baseDir, err := os.UserConfigDir()
	if err != nil || baseDir == "" {
		baseDir = "."
	}
	dir := filepath.Join(baseDir, "ticket-client")
	_ = os.MkdirAll(dir, 0o700)
	return &localStore{
		ticketsPath: filepath.Join(dir, "tickets.json"),
	}
}

func loadEndpointConfig() endpointConfig {
	userURL := defaultUserServiceURL
	bookingAddr := defaultBookingServiceAddr
	useTLS := defaultBookingUseTLS

	if v := os.Getenv("USER_SERVICE_URL"); v != "" {
		userURL = v
	}
	if v := os.Getenv("BOOKING_SERVICE_ADDR"); v != "" {
		bookingAddr = v
	}
	if v := os.Getenv("BOOKING_USE_TLS"); v != "" {
		useTLS = v == "true" || v == "1"
	}

	userURL = strings.TrimRight(strings.TrimSpace(userURL), "/")
	addr, inferredTLS, hasScheme := normalizeGRPCAddr(bookingAddr)
	if hasScheme {
		useTLS = inferredTLS
	}

	if userURL == "" || addr == "" {
		log.Fatal("missing endpoint configuration: set USER_SERVICE_URL/BOOKING_SERVICE_ADDR or .env defaults")
	}

	return endpointConfig{
		userServiceURL:     userURL,
		bookingServiceAddr: addr,
		bookingUseTLS:      useTLS,
	}
}

func (s *localStore) loadTickets() map[string][]TicketDTO {
	s.mu.Lock()
	defer s.mu.Unlock()

	res := make(map[string][]TicketDTO)
	data, err := os.ReadFile(s.ticketsPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return res
		}
		return res
	}
	_ = json.Unmarshal(data, &res)
	return res
}

func (s *localStore) saveTickets(tickets map[string][]TicketDTO) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.MarshalIndent(tickets, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.ticketsPath, data, 0o600)
}
