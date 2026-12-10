package hotelbooking

import (
	"context"
	"time"
)

type plainMessenger interface {
	SendPlainMessage(context.Context, string, string) error
}

func (w *Worker) ConfigureTelegram(sender plainMessenger, chatID string) {
	w.telegram = sender
	w.telegramChatID = chatID
}

func (s *Store) enqueueTelegram(ctx context.Context, key, kind string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO hotel_booking_telegram_outbox(attempt_key, kind, next_attempt_at)
		VALUES($1,$2,$3) ON CONFLICT(attempt_key, kind) DO NOTHING`, key, kind, now)
	return err
}

func (s *Store) claimTelegram(ctx context.Context, now time.Time, claim string) (staffNotification, error) {
	var row staffNotification
	err := s.db.GetContext(ctx, &row, `
		WITH claimed AS (
			UPDATE hotel_booking_telegram_outbox
			SET claim=$2, lease_until=$3, attempts=attempts+1, updated_at=now()
			WHERE (attempt_key, kind)=(
				SELECT attempt_key, kind FROM hotel_booking_telegram_outbox
				WHERE NOT sent AND next_attempt_at<=$1 AND (lease_until IS NULL OR lease_until<=$1)
				ORDER BY next_attempt_at, attempt_key, kind DESC FOR UPDATE SKIP LOCKED LIMIT 1
			)
			RETURNING attempt_key, kind, attempts
		)
		SELECT c.attempt_key, c.kind, c.attempts, a.result
		FROM claimed c JOIN hotel_booking_attempts a ON a.key=c.attempt_key`, now, claim, now.Add(time.Minute))
	return row, err
}

func (s *Store) telegramResult(ctx context.Context, row staffNotification, claim string, sent bool, next time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE hotel_booking_telegram_outbox
		SET sent=$3, next_attempt_at=$4, claim=NULL, lease_until=NULL, updated_at=now()
		WHERE attempt_key=$1 AND claim=$2 AND kind=$5`, row.Key, claim, sent, next, row.Kind)
	return err
}

func (w *Worker) tickTelegram(ctx context.Context) {
	w.tickStaffNotifications(ctx, "Telegram", w.service.store.claimTelegram, w.service.store.telegramResult, w.sendTelegram)
}

func (w *Worker) sendTelegram(ctx context.Context, row staffNotification) error {
	_, body, err := w.staffMessage(ctx, row)
	if err != nil {
		return err
	}
	return w.telegram.SendPlainMessage(ctx, w.telegramChatID, body)
}
