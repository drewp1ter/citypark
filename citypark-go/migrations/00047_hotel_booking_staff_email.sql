-- +goose Up
CREATE TABLE hotel_booking_staff_email_outbox (
    attempt_key uuid NOT NULL REFERENCES hotel_booking_attempts(key),
    kind text NOT NULL CHECK (kind IN ('confirmation', 'cancellation')),
    sent boolean NOT NULL DEFAULT false,
    attempts integer NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL,
    claim uuid,
    lease_until timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (attempt_key, kind)
);
CREATE INDEX hotel_booking_staff_email_pending
    ON hotel_booking_staff_email_outbox(next_attempt_at) WHERE NOT sent;

-- +goose Down
DROP TABLE hotel_booking_staff_email_outbox;
