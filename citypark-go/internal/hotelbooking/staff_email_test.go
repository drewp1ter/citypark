package hotelbooking

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/drewp1ter/citypark-go/internal/room"
	"github.com/drewp1ter/citypark-go/internal/settings"
)

func TestStaffEmailMessage(t *testing.T) {
	ctx := context.Background()
	result, err := json.Marshal(Reservation{
		ReservationID: "reservation-id", RoomTypeID: "single",
		CheckIn: "2026-12-01", CheckOut: "2026-12-03", Guests: 2,
		Price: Price{Currency: "RUB", Nights: 2, NightlyPriceKopecks: 400025, TotalKopecks: 800050},
	})
	if err != nil {
		t.Fatal(err)
	}
	m := &testMailer{}
	w := NewWorker(&Service{rooms: roomFake{value: room.Room{Name: "Номер <Люкс>"}}}, m, contactFake{}, nil)
	row := staffNotification{Kind: staffCancellation, Result: result}
	if err := w.sendStaffEmail(ctx, row); err == nil || m.calls != 0 {
		t.Fatalf("missing recipient: calls=%d, error=%v", m.calls, err)
	}
	w.contacts = contactFake{value: settings.Settings{Email: "hotel@example.com"}}
	if err := w.sendStaffEmail(ctx, staffNotification{Result: []byte("{")}); err == nil || m.calls != 0 {
		t.Fatalf("corrupt booking: calls=%d, error=%v", m.calls, err)
	}
	if err := w.sendStaffEmail(ctx, row); err != nil {
		t.Fatal(err)
	}
	const subject = "Бронирование гостиницы отменено"
	const body = subject + "\nБронирование: reservation-id\nТип номера: Номер <Люкс>\nЗаезд: 2026-12-01\nВыезд: 2026-12-03\nГостей: 2\nСтоимость: 8000.50 ₽"
	if m.to != "hotel@example.com" || m.subject != subject || m.body != body ||
		!strings.Contains(m.html, "Номер &lt;Люкс&gt;") || strings.Contains(m.html, "<Люкс>") {
		t.Fatalf("unexpected staff email: %q, %q, %q, %q", m.to, m.subject, m.body, m.html)
	}
}

func TestStaffEmailRecoveryAndRetry(t *testing.T) {
	h := newBooking(t)
	ctx := context.Background()
	h.service.store = NewStoreWithStaffEmail(h.db, false)
	rejected := createRequest(h.quote(stayRequest()))
	h.client.createError = &ProtocolError{409, "ROOM_UNAVAILABLE"}
	checkCode(t, h.request("POST", "/reservations", h.token, rejected), 409, "ROOM_UNAVAILABLE")
	req := createRequest(h.quote(stayRequest()))
	h.client.createError = errors.New("lost booking response")
	h.client.commitOnError = true
	checkCode(t, h.request("POST", "/reservations", h.token, req), 202, "")
	if h.count("hotel_booking_staff_email_outbox") != 0 {
		t.Fatal("queued staff email before confirmation")
	}

	guestMailer := &testMailer{}
	h.clock.now = h.clock.now.Add(time.Minute)
	h.worker(guestMailer).Tick(ctx)
	checkCode(t, h.request("GET", "/reservations/"+req.IdempotencyKey, h.token, nil), 200, "")
	checkCode(t, h.request("POST", "/reservations", h.token, req), 200, "")
	if h.count("hotel_booking_staff_email_outbox") != 1 || h.count("hotel_booking_telegram_outbox") != 0 ||
		guestMailer.calls != 1 || guestMailer.to != "Ivan@example.com" {
		t.Fatal("expected one staff email without Telegram and an independent guest confirmation")
	}

	contactStore := settings.NewStore(h.db)
	original, _, err := contactStore.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := contactStore.Put(ctx, original); err != nil {
			t.Error(err)
		}
	})
	setEmail := func(email string) {
		t.Helper()
		contact := original
		contact.Email = email
		if _, err := contactStore.Put(ctx, contact); err != nil {
			t.Fatal(err)
		}
	}
	setEmail("before@example.com")
	staffMailer := &testMailer{fail: true}
	w := h.worker(staffMailer)
	w.tickStaffEmail(ctx)
	w.tickStaffEmail(ctx)
	if staffMailer.calls != 1 || staffMailer.to != "before@example.com" {
		t.Fatalf("expected backoff after first SMTP failure: calls=%d, recipient=%q", staffMailer.calls, staffMailer.to)
	}
	if strings.Contains(h.logs.String(), "private smtp detail") || strings.Contains(h.logs.String(), staffMailer.to) {
		t.Fatal("staff delivery logs include private details")
	}

	setEmail("after@example.com")
	h.clock.now = h.clock.now.Add(30 * time.Second)
	staffMailer.fail = false
	staffMailer.block, staffMailer.entered = make(chan struct{}), make(chan struct{})
	entered := staffMailer.entered
	pollCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.tickStaffEmail(pollCtx)
	}()
	defer func() {
		cancel()
		<-done
	}()
	select {
	case <-entered:
	case <-done:
		t.Fatal("retry did not send")
	case <-pollCtx.Done():
		t.Fatal("timed out waiting for retry")
	}
	secondMailer := &testMailer{}
	h.worker(secondMailer).tickStaffEmail(pollCtx)
	close(staffMailer.block)
	<-done
	if secondMailer.calls != 0 || staffMailer.calls != 2 || staffMailer.to != "after@example.com" ||
		staffMailer.subject != "Новое бронирование гостиницы" {
		t.Fatalf("unexpected staff retry: calls=%d, second worker=%d, recipient=%q, subject=%q",
			staffMailer.calls, secondMailer.calls, staffMailer.to, staffMailer.subject)
	}
	if _, err := h.service.store.claimStaffEmail(ctx, h.clock.now.Add(time.Hour), randomID()); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("sent staff notification is still claimable: %v", err)
	}
}

func TestStaffEmailCancellation(t *testing.T) {
	h := newBooking(t)
	h.service.EnableCancellation("https://hotel.example", strings.Repeat("s", 32))
	client := &cancellationBookingFake{bookingFake: h.client}
	h.service.client = client
	req := createRequest(h.quote(stayRequest()))
	checkCode(t, h.request("POST", "/reservations", h.token, req), 201, "")
	h.service.store = NewStoreWithStaffEmail(h.db, true)
	call := func(method string, code int) {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1/hotel/cancellation", nil)
		r.Header.Set("X-Hotel-Cancellation-Token", h.service.cancellation.token(req.IdempotencyKey))
		response := httptest.NewRecorder()
		h.handler.ServeHTTP(response, r)
		checkCode(t, response, code, "")
	}
	client.status = "eligible"
	call(http.MethodGet, 200)
	client.err = errors.New("lost cancellation response")
	call(http.MethodPost, 202)
	if h.count("hotel_booking_staff_email_outbox") != 0 {
		t.Fatal("queued a historical confirmation or an unconfirmed cancellation")
	}

	client.status, client.err = "canceled", nil
	call(http.MethodGet, 200)
	call(http.MethodPost, 200)
	call(http.MethodGet, 200)
	if h.count("hotel_booking_staff_email_outbox") != 1 || h.count("hotel_booking_telegram_outbox") != 1 {
		t.Fatal("expected one cancellation alert per channel")
	}
	ctx := context.Background()
	m := &testMailer{fail: true}
	w := h.worker(m)
	w.contacts = contactFake{value: settings.Settings{Email: "hotel@example.com"}}
	telegram := &testStaffTelegram{}
	w.ConfigureTelegram(telegram, "chat")
	w.tickStaffEmail(ctx)
	w.tickTelegram(ctx)
	call(http.MethodGet, 200)
	h.clock.now = h.clock.now.Add(30 * time.Second)
	m.fail = false
	w.tickStaffEmail(ctx)
	w.tickTelegram(ctx)
	if m.calls != 2 || m.subject != "Бронирование гостиницы отменено" || telegram.calls != 1 {
		t.Fatalf("unexpected cancellation delivery: email=%d, subject=%q, Telegram=%d", m.calls, m.subject, telegram.calls)
	}
}

func TestStaffEmailConfirmationRollsBack(t *testing.T) {
	h := newBooking(t)
	ctx := context.Background()
	h.service.store = NewStoreWithStaffEmail(h.db, true)
	req := createRequest(h.quote(stayRequest()))
	if _, err := h.db.Exec(`ALTER TABLE hotel_booking_staff_email_outbox ADD CONSTRAINT test_no_staff_email CHECK (false)`); err != nil {
		t.Fatal(err)
	}
	removeConstraint := func() {
		t.Helper()
		if _, err := h.db.Exec(`ALTER TABLE hotel_booking_staff_email_outbox DROP CONSTRAINT IF EXISTS test_no_staff_email`); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(removeConstraint)
	checkCode(t, h.request("POST", "/reservations", h.token, req), 202, "")
	if h.count("hotel_booking_email_outbox") != 0 || h.count("hotel_booking_telegram_outbox") != 0 ||
		h.count("hotel_booking_staff_email_outbox") != 0 {
		t.Fatal("confirmation and outboxes were partially committed")
	}
	removeConstraint()
	h.clock.now = h.clock.now.Add(time.Minute)
	h.worker(&testMailer{}).Tick(ctx)
	checkCode(t, h.request("GET", "/reservations/"+req.IdempotencyKey, h.token, nil), 200, "")
	if h.count("hotel_booking_staff_email_outbox") != 1 || h.count("hotel_booking_telegram_outbox") != 1 || h.client.calls != 1 {
		t.Fatal("recovery lost staff alerts or recreated the booking")
	}

	withoutEmail := createRequest(h.quote(stayRequest()))
	withoutEmail.Guest.Email = ""
	checkCode(t, h.request("POST", "/reservations", h.token, withoutEmail), 201, "")
	if h.count("hotel_booking_staff_email_outbox") != 2 || h.count("hotel_booking_telegram_outbox") != 2 {
		t.Fatal("direct confirmation without a guest email did not enqueue both staff alerts")
	}
}

type testStaffTelegram struct{ calls int }

func (t *testStaffTelegram) SendPlainMessage(context.Context, string, string) error {
	t.calls++
	return nil
}
