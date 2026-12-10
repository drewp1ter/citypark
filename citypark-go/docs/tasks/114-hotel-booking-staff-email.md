# Task 114: Email hotel booking alerts to staff

## Goal

Send staff an email when 1C confirms a website booking or when the online cancellation API first observes a confirmed cancellation.

## Depends on

Tasks 106 and 107 and the cancellation workflow in migration 46.

## Read first

- `docs/tasks/CONVENTIONS.md`
- `internal/hotelbooking/store.go`
- `internal/hotelbooking/worker.go`
- `internal/hotelbooking/cancellation.go`

## Behavior

- Migration 47 adds a dedicated staff email outbox, unique by booking attempt and event. Queue confirmation within the booking transaction, including recovery. Queue cancellation on a confirmed result from either cancellation route. Repeated requests keep the original outbox rows.
- Use `settings.Settings.Email` at delivery time and send via the existing SMTP client. Include the same Russian booking details as Telegram, with plain-text and escaped HTML versions.
- Poll independently from Telegram and guest notifications. Use the existing lease and retry schedule with sanitized warnings. Keep missing-recipient and SMTP failures pending.
- Existing bookings do not receive booking confirmation emails retroactively. A cancellation first observed after rollout can trigger an alert for an older booking.
- Restore the documented startup validation for enabled bookings. Require a valid 1C booking URL, separate booking credentials, and HTTPS in production.

## Tests

Verify migration apply and rollback, booking confirmation and recovery, rejection, cancellation status recovery, deduplication, transaction rollback, delivery content, concurrent claims, backoff, and recipient changes. Use the configured PostgreSQL test database and fake delivery services. The existing `TestBookingConfig` covers the restored startup validation.

## Done when

Run the formatting, build, vet, serial test and coverage checks in CONVENTIONS. Verify the API documentation and deployment instructions describe the delivery behavior and recipient.
