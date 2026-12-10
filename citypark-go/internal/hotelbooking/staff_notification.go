package hotelbooking

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const (
	staffConfirmation = "confirmation"
	staffCancellation = "cancellation"
)

type staffNotification struct {
	Key      string          `db:"attempt_key"`
	Kind     string          `db:"kind"`
	Attempts int             `db:"attempts"`
	Result   json.RawMessage `db:"result"`
}

func (s *Store) enqueueStaffNotifications(ctx context.Context, key, kind string, now time.Time) error {
	if s.queueTelegram {
		if err := s.enqueueTelegram(ctx, key, kind, now); err != nil {
			return err
		}
	}
	if s.queueStaffEmail {
		_, err := s.db.ExecContext(ctx, `
			INSERT INTO hotel_booking_staff_email_outbox(attempt_key, kind, next_attempt_at)
			VALUES($1,$2,$3) ON CONFLICT(attempt_key, kind) DO NOTHING`, key, kind, now)
		return err
	}
	return nil
}

func (w *Worker) tickStaffNotifications(ctx context.Context, channel string,
	claimNext func(context.Context, time.Time, string) (staffNotification, error),
	acknowledge func(context.Context, staffNotification, string, bool, time.Time) error,
	send func(context.Context, staffNotification) error,
) {
	logPrefix := "hotel booking " + channel
	for i := 0; i < 100 && ctx.Err() == nil; i++ {
		claim := randomID()
		row, err := claimNext(ctx, w.service.clock.Now(), claim)
		if errors.Is(err, sql.ErrNoRows) {
			return
		}
		if err != nil {
			w.log.Warn(logPrefix + " storage unavailable")
			return
		}
		sendCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		sent := send(sendCtx, row) == nil
		cancel()
		if !sent {
			w.log.Warn(logPrefix + " notification pending")
		}
		next := w.service.clock.Now().Add(notificationBackoff(row.Attempts))
		if err := acknowledge(ctx, row, claim, sent, next); err != nil {
			w.log.Warn(logPrefix + " acknowledgement unavailable")
		}
	}
}

func (w *Worker) staffMessage(ctx context.Context, row staffNotification) (subject, body string, err error) {
	var result Reservation
	if err := json.Unmarshal(row.Result, &result); err != nil {
		return "", "", ErrUnavailable
	}
	reference := result.ReservationNumber
	if reference == "" {
		reference = result.ReservationID
	}
	roomName := result.RoomTypeID
	if room, err := w.service.rooms.Get(ctx, result.RoomTypeID); err == nil && room.Name != "" {
		roomName = room.Name
	}
	subject = "Новое бронирование гостиницы"
	if row.Kind == staffCancellation {
		subject = "Бронирование гостиницы отменено"
	}
	body = fmt.Sprintf("%s\nБронирование: %s\nТип номера: %s\nЗаезд: %s\nВыезд: %s\nГостей: %d\nСтоимость: %s ₽",
		subject, reference, roomName, result.CheckIn, result.CheckOut, result.Guests, result.Price.TotalKopecks.String())
	return subject, body, nil
}
