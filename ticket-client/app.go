package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	bookingpb "github.com/Em1rGuven/ticketBooking/ticket-client/booking-service"
	"github.com/joho/godotenv"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

func init() {
	_ = godotenv.Load(".env")
	defaultBookingServiceAddr = os.Getenv("defaultBookingServiceAddr")
	defaultUserServiceURL = os.Getenv("defaultUserServiceURL")
	tls := os.Getenv("defaultBookingUseTLS")
	if tls == "true" {
		defaultBookingUseTLS = true
	}

	if tls == "" || defaultBookingServiceAddr == "" || defaultUserServiceURL == "" {
		log.Fatal(".env cannot be readen")
	}
}

type App struct {
	ctx   context.Context
	store *localStore
	auth  *authClient
	cfg   endpointConfig

	mu                sync.Mutex
	token             string
	userID            int
	username          string
	isAdmin           bool
	expiresAt         int64
	conn              *grpc.ClientConn
	bookingClient     bookingpb.BookingServiceClient
	roomsCache        map[string]RoomSummaryDTO
	activeRoomID      string
	activeRoomTitle   string
	activeRoomExpires int64
	streamCancel      context.CancelFunc
	streamGen         uint64
	tickets           map[string][]TicketDTO
}

func NewApp() *App {
	store := newLocalStore()
	return &App{
		store:      store,
		auth:       newAuthClient(),
		cfg:        loadEndpointConfig(),
		roomsCache: make(map[string]RoomSummaryDTO),
		tickets:    store.loadTickets(),
	}
}

func (a *App) startup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	a.mu.Unlock()
}

func (a *App) shutdown(ctx context.Context) {
	a.leaveCurrentRoomInternal()
	a.mu.Lock()
	conn := a.conn
	a.conn = nil
	a.bookingClient = nil
	a.mu.Unlock()
	if conn != nil {
		_ = conn.Close()
	}
}

func (a *App) baseContext() context.Context {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}

func (a *App) GetSession() SessionInfo {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.token == "" {
		return SessionInfo{LoggedIn: false}
	}
	return SessionInfo{
		LoggedIn:  true,
		UserID:    a.userID,
		Username:  a.username,
		IsAdmin:   a.isAdmin,
		ExpiresAt: a.expiresAt,
	}
}

func (a *App) Login(username, password string) (SessionInfo, error) {
	return a.doAuth("/login", username, password)
}

func (a *App) Register(username, password string) (SessionInfo, error) {
	return a.doAuth("/register", username, password)
}

func (a *App) doAuth(path, username, password string) (SessionInfo, error) {
	ctx, cancel := context.WithTimeout(a.baseContext(), 10*time.Second)
	defer cancel()

	token, claims, err := a.auth.authenticate(ctx, a.cfg.userServiceURL, path, username, password)
	if err != nil {
		return SessionInfo{}, err
	}

	cleanName := strings.TrimSpace(username)
	a.mu.Lock()
	a.token = token
	a.userID = claims.UserID
	a.username = cleanName
	a.isAdmin = claims.IsAdmin
	a.expiresAt = claims.Exp
	a.mu.Unlock()

	return SessionInfo{
		LoggedIn:  true,
		UserID:    claims.UserID,
		Username:  cleanName,
		IsAdmin:   claims.IsAdmin,
		ExpiresAt: claims.Exp,
	}, nil
}

func (a *App) Logout() error {
	a.leaveCurrentRoomInternal()
	a.mu.Lock()
	a.token = ""
	a.userID = 0
	a.username = ""
	a.isAdmin = false
	a.expiresAt = 0
	a.roomsCache = make(map[string]RoomSummaryDTO)
	a.mu.Unlock()
	return nil
}

func (a *App) ensureBookingClient() (bookingpb.BookingServiceClient, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.bookingClient != nil {
		return a.bookingClient, nil
	}

	var creds credentials.TransportCredentials
	if a.cfg.bookingUseTLS {
		creds = credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12})
	} else {
		creds = insecure.NewCredentials()
	}

	conn, err := grpc.NewClient(a.cfg.bookingServiceAddr, grpc.WithTransportCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("booking servisine bağlanılamadı: %w", err)
	}
	a.conn = conn
	a.bookingClient = bookingpb.NewBookingServiceClient(conn)
	return a.bookingClient, nil
}

func (a *App) authMetadataContext(base context.Context) (context.Context, error) {
	a.mu.Lock()
	token := a.token
	a.mu.Unlock()
	if token == "" {
		return nil, errors.New("önce giriş yapmalısınız")
	}
	return metadata.NewOutgoingContext(base, metadata.Pairs("authorization", "Bearer "+token)), nil
}

func (a *App) isCurrentUserAdmin() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.isAdmin
}

func (a *App) ListRooms() ([]RoomSummaryDTO, error) {
	if a.isCurrentUserAdmin() {
		return nil, errors.New("yönetici hesapları yalnızca etkinlik oluşturma ekranına erişebilir")
	}

	client, err := a.ensureBookingClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(a.baseContext(), 8*time.Second)
	defer cancel()

	resp, err := client.ListRooms(ctx, &bookingpb.ListRoomsRequest{})
	if err != nil {
		return nil, mapGRPCError(err, "etkinlik listesi alınamadı")
	}

	rooms := make([]RoomSummaryDTO, 0, len(resp.GetRooms()))
	cache := make(map[string]RoomSummaryDTO, len(resp.GetRooms()))
	for _, r := range resp.GetRooms() {
		dto := RoomSummaryDTO{
			RoomID:          r.GetRoomId(),
			RoomTitle:       r.GetRoomTitle(),
			RoomDescription: r.GetRoomDescription(),
			ExpiresAtMs:     r.GetExpiresAtMs(),
		}
		rooms = append(rooms, dto)
		cache[dto.RoomID] = dto
	}

	sort.Slice(rooms, func(i, j int) bool {
		return rooms[i].ExpiresAtMs < rooms[j].ExpiresAtMs
	})

	a.mu.Lock()
	a.roomsCache = cache
	a.mu.Unlock()

	return rooms, nil
}

func (a *App) CreateRoom(req CreateRoomInput) (string, error) {
	if !a.isCurrentUserAdmin() {
		return "", errors.New("etkinlik oluşturmak için yönetici yetkisi gerekiyor")
	}

	title := strings.TrimSpace(req.RoomTitle)
	desc := strings.TrimSpace(req.RoomDescription)
	if title == "" {
		return "", errors.New("etkinlik başlığı boş olamaz")
	}
	if req.RowCount <= 0 || req.RowCount > 50 || req.ColCount <= 0 || req.ColCount > 50 {
		return "", errors.New("sıra ve sütun sayısı 1 ile 50 arasında olmalıdır")
	}
	maxDurationMs := int64(365 * 24 * time.Hour / time.Millisecond)
	if req.DurationMs < 1000 || req.DurationMs > maxDurationMs {
		return "", errors.New("süre 1 saniye ile 365 gün arasında olmalıdır")
	}

	client, err := a.ensureBookingClient()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(a.baseContext(), 8*time.Second)
	defer cancel()
	ctx, err = a.authMetadataContext(ctx)
	if err != nil {
		return "", err
	}

	resp, err := client.CreateRoom(ctx, &bookingpb.CreateRoomRequest{
		RoomTitle:       title,
		RoomDescription: desc,
		RowCount:        req.RowCount,
		ColCount:        req.ColCount,
		DurationMs:      req.DurationMs,
	})
	if err != nil {
		return "", mapGRPCError(err, "etkinlik oluşturulamadı")
	}
	return resp.GetRoomId(), nil
}

func (a *App) JoinEvent(roomID string) (RoomDetailsDTO, error) {
	if a.isCurrentUserAdmin() {
		return RoomDetailsDTO{}, errors.New("yönetici hesapları etkinliklere katılamaz")
	}

	roomID = strings.TrimSpace(roomID)
	if roomID == "" {
		return RoomDetailsDTO{}, errors.New("geçersiz etkinlik kimliği")
	}

	a.leaveCurrentRoomInternal()

	client, err := a.ensureBookingClient()
	if err != nil {
		return RoomDetailsDTO{}, err
	}

	joinCtx, joinCancel := context.WithTimeout(a.baseContext(), 8*time.Second)
	defer joinCancel()
	joinCtx, err = a.authMetadataContext(joinCtx)
	if err != nil {
		return RoomDetailsDTO{}, err
	}

	resp, err := client.JoinRoom(joinCtx, &bookingpb.JoinRoomRequest{RoomId: roomID})
	if err != nil {
		return RoomDetailsDTO{}, mapGRPCError(err, "etkinliğe girilemedi")
	}

	a.mu.Lock()
	summary, found := a.roomsCache[roomID]
	a.mu.Unlock()
	if !found {
		if rooms, listErr := a.ListRooms(); listErr == nil {
			for _, r := range rooms {
				if r.RoomID == roomID {
					summary = r
					found = true
					break
				}
			}
		}
	}
	if !found {
		summary.RoomTitle = "Etkinlik"
	}

	booked := make([]SeatDTO, 0, len(resp.GetBookedSeats()))
	for _, s := range resp.GetBookedSeats() {
		if s == nil {
			continue
		}
		booked = append(booked, SeatDTO{Row: s.GetRow(), Col: s.GetCol()})
	}

	streamCtx, streamCancel := context.WithCancel(a.baseContext())
	streamCtx, err = a.authMetadataContext(streamCtx)
	if err != nil {
		streamCancel()
		return RoomDetailsDTO{}, err
	}

	stream, err := client.StreamSeatUpdates(streamCtx, &bookingpb.StreamSeatUpdatesRequest{RoomId: roomID})
	if err != nil {
		streamCancel()
		return RoomDetailsDTO{}, mapGRPCError(err, "canlı koltuk akışı başlatılamadı")
	}

	a.mu.Lock()
	a.streamGen++
	gen := a.streamGen
	a.activeRoomID = roomID
	a.activeRoomTitle = summary.RoomTitle
	a.activeRoomExpires = resp.GetExpiresAtMs()
	a.streamCancel = streamCancel
	a.mu.Unlock()

	go a.readSeatStream(gen, roomID, stream)

	return RoomDetailsDTO{
		RoomID:          roomID,
		RoomTitle:       summary.RoomTitle,
		RoomDescription: summary.RoomDescription,
		RowCount:        resp.GetRowCount(),
		ColCount:        resp.GetColCount(),
		ExpiresAtMs:     resp.GetExpiresAtMs(),
		BookedSeats:     booked,
		StreamGen:       gen,
	}, nil
}

func (a *App) readSeatStream(gen uint64, roomID string, stream bookingpb.BookingService_StreamSeatUpdatesClient) {
	wailsCtx := a.baseContext()
	defer func() {
		a.mu.Lock()
		if a.streamGen == gen {
			cancel := a.streamCancel
			a.streamCancel = nil
			a.activeRoomID = ""
			a.mu.Unlock()
			if cancel != nil {
				cancel()
			}
			return
		}
		a.mu.Unlock()
	}()

	for {
		msg, err := stream.Recv()
		if err != nil {
			if !a.isCurrentStream(gen) {
				return
			}
			reason := "Canlı bağlantı kapandı."
			if errors.Is(err, io.EOF) {
				reason = "Sunucu akışı sonlandırdı (etkinlik süresi dolmuş olabilir)."
			} else {
				reason = mapGRPCError(err, "canlı bağlantı kesildi").Error()
			}
			runtime.EventsEmit(wailsCtx, "stream:closed", StreamClosedEvent{
				RoomID: roomID,
				Gen:    gen,
				Reason: reason,
			})
			return
		}

		if !a.isCurrentStream(gen) {
			return
		}

		rawSeats := msg.GetSeat()
		if len(rawSeats) == 0 {
			continue
		}
		seats := make([]SeatDTO, 0, len(rawSeats))
		for _, s := range rawSeats {
			if s == nil {
				continue
			}
			seats = append(seats, SeatDTO{Row: s.GetRow(), Col: s.GetCol()})
		}
		if len(seats) > 0 {
			runtime.EventsEmit(wailsCtx, "seat:update", SeatUpdateEvent{
				RoomID: roomID,
				Gen:    gen,
				Seats:  seats,
			})
		}
	}
}

func (a *App) isCurrentStream(gen uint64) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.streamGen == gen && a.activeRoomID != ""
}

func (a *App) LeaveCurrentRoom() error {
	a.leaveCurrentRoomInternal()
	return nil
}

func (a *App) leaveCurrentRoomInternal() {
	a.mu.Lock()
	roomID := a.activeRoomID
	cancel := a.streamCancel
	client := a.bookingClient
	token := a.token
	a.streamGen++
	a.activeRoomID = ""
	a.activeRoomTitle = ""
	a.activeRoomExpires = 0
	a.streamCancel = nil
	a.mu.Unlock()

	if cancel != nil {
		cancel()
	}

	if roomID != "" && client != nil && token != "" {
		ctx, c := context.WithTimeout(context.Background(), 3*time.Second)
		ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", "Bearer "+token))
		_, _ = client.LeaveRoom(ctx, &bookingpb.LeaveRoomRequest{RoomId: roomID})
		c()
	}
}

func (a *App) BookSeat(roomID string, row, col int32, card CardInput) (BookSeatResultDTO, error) {
	if a.isCurrentUserAdmin() {
		return BookSeatResultDTO{}, errors.New("yönetici hesapları bilet satın alamaz")
	}
	if roomID == "" || row <= 0 || col <= 0 {
		return BookSeatResultDTO{}, errors.New("geçersiz koltuk seçimi")
	}
	if err := validateCard(card); err != nil {
		return BookSeatResultDTO{}, err
	}

	client, err := a.ensureBookingClient()
	if err != nil {
		return BookSeatResultDTO{}, err
	}

	ctx, cancel := context.WithTimeout(a.baseContext(), 12*time.Second)
	defer cancel()
	ctx, err = a.authMetadataContext(ctx)
	if err != nil {
		return BookSeatResultDTO{}, err
	}

	resp, err := client.BookSeat(ctx, &bookingpb.BookSeatRequest{
		RoomId: roomID,
		Seat:   &bookingpb.Seat{Row: row, Col: col},
	})
	if err != nil {
		lower := strings.ToLower(err.Error())
		if strings.Contains(lower, "booking failed") {
			return BookSeatResultDTO{}, errors.New("ödeme veya rezervasyon tamamlanamadı, lütfen tekrar deneyin")
		}
		return BookSeatResultDTO{}, mapGRPCError(err, "rezervasyon isteği başarısız")
	}

	switch resp.GetStatus() {
	case bookingpb.BookingStatus_BOOKING_STATUS_CONFIRMED:
		ticket := a.recordTicket(roomID, row, col)
		return BookSeatResultDTO{
			Status:  "CONFIRMED",
			Message: "İşlem başarılı, rezervasyonunuz tamamdır.",
			Row:     row,
			Col:     col,
			Ticket:  &ticket,
		}, nil
	case bookingpb.BookingStatus_BOOKING_STATUS_ALREADY_BOOKED:
		return BookSeatResultDTO{
			Status:  "ALREADY_BOOKED",
			Message: "Bu koltuk az önce başka bir kullanıcı tarafından kapıldı.",
			Row:     row,
			Col:     col,
		}, nil
	case bookingpb.BookingStatus_BOOKING_STATUS_EXPIRED:
		return BookSeatResultDTO{
			Status:  "EXPIRED",
			Message: "Etkinliğin rezervasyon süresi dolmuştur.",
			Row:     row,
			Col:     col,
		}, nil
	case bookingpb.BookingStatus_BOOKING_STATUS_INVALID_SEAT:
		return BookSeatResultDTO{
			Status:  "INVALID_SEAT",
			Message: "Seçilen koltuk geçersiz.",
			Row:     row,
			Col:     col,
		}, nil
	default:
		return BookSeatResultDTO{
			Status:  "UNKNOWN",
			Message: "Beklenmeyen rezervasyon yanıtı alındı.",
			Row:     row,
			Col:     col,
		}, nil
	}
}

func (a *App) recordTicket(roomID string, row, col int32) TicketDTO {
	a.mu.Lock()
	title := a.activeRoomTitle
	expires := a.activeRoomExpires
	if summary, ok := a.roomsCache[roomID]; ok {
		if title == "" {
			title = summary.RoomTitle
		}
		if expires == 0 {
			expires = summary.ExpiresAtMs
		}
	}
	if title == "" {
		title = "Etkinlik"
	}

	ticket := TicketDTO{
		RoomID:        roomID,
		RoomTitle:     title,
		ExpiresAtMs:   expires,
		Row:           row,
		Col:           col,
		PurchasedAtMs: time.Now().UnixMilli(),
	}

	key := a.ticketScopeKeyLocked()
	if a.tickets == nil {
		a.tickets = make(map[string][]TicketDTO)
	}
	a.tickets[key] = append([]TicketDTO{ticket}, a.tickets[key]...)
	snapshot := make(map[string][]TicketDTO, len(a.tickets))
	for k, v := range a.tickets {
		cp := make([]TicketDTO, len(v))
		copy(cp, v)
		snapshot[k] = cp
	}
	a.mu.Unlock()

	_ = a.store.saveTickets(snapshot)
	return ticket
}

func (a *App) GetMyTickets() ([]TicketDTO, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.token == "" || a.isAdmin {
		return []TicketDTO{}, nil
	}
	key := a.ticketScopeKeyLocked()
	list := a.tickets[key]
	res := make([]TicketDTO, len(list))
	copy(res, list)
	return res, nil
}

func (a *App) ticketScopeKeyLocked() string {
	return fmt.Sprintf("%s|%d", strings.ToLower(a.cfg.bookingServiceAddr), a.userID)
}

func validateCard(card CardInput) error {
	if strings.TrimSpace(card.Holder) == "" {
		return errors.New("kart üzerindeki isim boş bırakılamaz")
	}
	var digits int
	for _, r := range card.Number {
		if unicode.IsDigit(r) {
			digits++
		}
	}
	if digits < 13 || digits > 19 {
		return errors.New("kart numarası 13-19 haneli olmalıdır")
	}
	expiry := strings.TrimSpace(card.Expiry)
	parts := strings.Split(expiry, "/")
	if len(parts) != 2 || len(parts[0]) != 2 || len(parts[1]) != 2 {
		return errors.New("son kullanma tarihi AA/YY biçiminde olmalıdır")
	}
	month, errM := strconv.Atoi(parts[0])
	_, errY := strconv.Atoi(parts[1])
	if errM != nil || errY != nil || month < 1 || month > 12 {
		return errors.New("son kullanma tarihi geçersiz (AA: 01-12)")
	}
	var cvvDigits int
	for _, r := range card.CVV {
		if unicode.IsDigit(r) {
			cvvDigits++
		}
	}
	if cvvDigits < 3 || cvvDigits > 4 {
		return errors.New("CVV 3 veya 4 haneli olmalıdır")
	}
	return nil
}

func normalizeGRPCAddr(raw string) (addr string, inferredTLS bool, hasScheme bool) {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "https://") {
		s = strings.TrimPrefix(s, "https://")
		inferredTLS = true
		hasScheme = true
	} else if strings.HasPrefix(s, "http://") {
		s = strings.TrimPrefix(s, "http://")
		inferredTLS = false
		hasScheme = true
	}
	if idx := strings.IndexByte(s, '/'); idx >= 0 {
		s = s[:idx]
	}
	s = strings.TrimSpace(s)
	if s != "" && !strings.Contains(s, ":") && hasScheme {
		if inferredTLS {
			s += ":443"
		} else {
			s += ":80"
		}
	}
	return s, inferredTLS, hasScheme
}

func mapGRPCError(err error, fallback string) error {
	lower := strings.ToLower(err.Error())
	switch {
	case strings.Contains(lower, "already joined"):
		return errors.New("bu etkinliğe zaten bağlısınız, lütfen birkaç saniye sonra tekrar deneyin")
	case strings.Contains(lower, "doesn't exist"):
		return errors.New("etkinlik bulunamadı veya süresi doldu")
	case strings.Contains(lower, "unauthorized"):
		return errors.New("bu işlem için yetkiniz bulunmuyor")
	case strings.Contains(lower, "invalid token") || strings.Contains(lower, "authorization") || strings.Contains(lower, "metadata"):
		return errors.New("oturum doğrulaması başarısız, lütfen tekrar giriş yapın")
	case strings.Contains(lower, "deadline exceeded"):
		return errors.New("sunucu zamanında yanıt vermedi")
	case strings.Contains(lower, "connection refused") || strings.Contains(lower, "unavailable"):
		return errors.New("booking servisine bağlanılamadı, bağlantıyı kontrol edin")
	default:
		return fmt.Errorf("%s: %s", fallback, err.Error())
	}
}
