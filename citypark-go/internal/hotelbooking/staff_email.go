package hotelbooking

import (
	"context"
	"html"
	"time"
)

func (s *Store) claimStaffEmail(ctx context.Context, now time.Time, claim string) (staffNotification, error) {
	var row staffNotification
	err := s.db.GetContext(ctx, &row, `
		WITH claimed AS (
			UPDATE hotel_booking_staff_email_outbox
			SET claim=$2, lease_until=$3, attempts=attempts+1, updated_at=now()
			WHERE (attempt_key, kind)=(
				SELECT attempt_key, kind FROM hotel_booking_staff_email_outbox
				WHERE NOT sent AND next_attempt_at<=$1 AND (lease_until IS NULL OR lease_until<=$1)
				ORDER BY next_attempt_at, attempt_key, kind DESC FOR UPDATE SKIP LOCKED LIMIT 1
			)
			RETURNING attempt_key, kind, attempts
		)
		SELECT c.attempt_key, c.kind, c.attempts, a.result
		FROM claimed c JOIN hotel_booking_attempts a ON a.key=c.attempt_key`, now, claim, now.Add(time.Minute))
	return row, err
}

func (s *Store) staffEmailResult(ctx context.Context, row staffNotification, claim string, sent bool, next time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE hotel_booking_staff_email_outbox
		SET sent=$3, next_attempt_at=$4, claim=NULL, lease_until=NULL, updated_at=now()
		WHERE attempt_key=$1 AND claim=$2 AND kind=$5`, row.Key, claim, sent, next, row.Kind)
	return err
}

func (w *Worker) tickStaffEmail(ctx context.Context) {
	w.tickStaffNotifications(ctx, "staff email", w.service.store.claimStaffEmail, w.service.store.staffEmailResult, w.sendStaffEmail)
}

func (w *Worker) sendStaffEmail(ctx context.Context, row staffNotification) error {
	contacts, _, err := w.contacts.Get(ctx)
	if err != nil || contacts.Email == "" {
		return ErrUnavailable
	}
	subject, body, err := w.staffMessage(ctx, row)
	if err != nil {
		return err
	}
	return w.mailer.SendAlternative(ctx, contacts.Email, subject, body,
		`<pre style="white-space:pre-wrap">`+html.EscapeString(body)+"</pre>")
}
