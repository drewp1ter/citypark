# Progress

Planned feature: [My addresses](MY_ADDRESSES.md). Task 96 is complete; follow the remaining task queue. Follow the unchecked queue below.

## Homepage menu
- [x] [92 Homepage menu configuration](92-homepage-menu.md) [91]
  - Public GET/admin PUT, atomic validated selections, independent migration, OpenAPI/API docs and iiko-sync preservation are complete. Formatting/build/vet/full tests pass; coverage: homepagemenu 95.7%, app 98.3%, iiko 94.1%.
  - Fixed an existing promo configuration test prerequisite: explicitly enable its independent global switch and restore the original settings afterward; assertions unchanged.

Take the first unchecked task. Tick it only when every "Done when" command passes. The numbers in brackets are the tasks it depends on.

## Foundation
- [x] 01 Repo skeleton and health endpoint
- [x] 02 Config [01]
- [x] 03 httpx: JSON responses and errors [01]
- [x] 04 Logging and middleware [03]
- [x] 05 Validation [03]
- [x] 06 Store: database connection and transactions [01]
- [x] 07 Migrations and schema [06]
- [x] 08 Test utilities [07]
- [x] 09 Clock, sale windows and money [01]

## Auth and users
- [x] 10 Passwords and JWT [09]
- [x] 11 Auth middleware [03, 10]
- [x] 12 User store [08]
- [x] 13 Sign-up and sign-in [05, 10, 12]
- [x] 14 Current user endpoints and admin bootstrap [11, 13]

## Simple CRUD
- [x] 15 Addresses [08, 11]
- [x] 16 Delivery prices [08, 09, 11]

## Catalog
- [x] 17 Catalog store [08, 09]
- [x] 18 Category endpoints [17]
- [x] 19 Product endpoints [18]

## Integration clients
- [x] 20 iiko client [01]
- [x] 21 iiko sync: categories and products [08, 09, 20]
- [x] 22 iiko sync: images, tags, endpoint [21]
- [x] 23 Telegram client and order message [09]
- [x] 24 Moneta signatures [09]

## Orders
- [x] 25 Order store [12, 15, 17]
- [x] 25b Order store: payment state and duplicate lookup [25]
- [x] 26 Order service: create [16, 25b]
- [x] 27 Create-order endpoint and working hours [26]
- [x] 28 Order read endpoints [27]
- [x] 29 Order admin endpoints [28]
- [x] 30 Moneta payment callback [27]

## Shipping
- [x] 31 Application wiring [02, 04, 14, 16, 18, 19, 22, 23, 24, 27, 29, 30]
- [x] 32 Seed command [31]
- [x] 33 Dockerfile, env example, README [31]
- [x] 34 OpenAPI document [31]
- [-] 35 Legacy data migration command [31] SKIPPED

## iiko API v2 and menu/v3
- [x] 36 iiko v2 auth and config [33]
- [x] 37 iiko menu/v3 client and menus table [36]
- [x] 38 iiko sync from menu/v3 [37]
- [x] 39 Hidden categories [38]
- [x] 40 Product descriptions from iiko [39]
  - Not checked against real iiko: no credentials in this session. After `POST /iiko/update-products`, run `curl localhost:3000/api/v1/products?pageSize=500` and count non-empty `description`s.

## Hotel
- [x] 41 Hotel free rooms webhook [31]

## Admin panel support (see ../docs/adr/0001-admin-panel.md)
- [x] 42 Order search filters [29]
- [x] 43 Menu sync for admins, one sync at a time [38]
- [x] 44 Scheduled menu sync [43]
- [x] 45 Image uploads [31]
- [-] 46 Dish photos from the admin REMOVED: dish photos come from iiko (`syncImages`)
- [x] 47 Rich text sanitizer
  - Relative links get `rel="noreferrer"` only and external ones `rel="noreferrer noopener" target="_blank"`: bluemonday adds `noopener` only together with `target=_blank`. Tests pin this output.
- [x] 48 Hotel rooms content [45, 47]
- [x] 49 News [45, 47]
- [x] 50 Content blocks [45, 47]
- [x] 51 Site settings [31]
- [x] 52 Hotel prices [41]
- [x] 53 Hotel reports from 1C [31]
  - Owner to do: with real `ONEC_*` values run `curl -s -H "Authorization: Bearer $ADMIN_TOKEN" 'localhost:3000/api/v1/reports/hotel/sales?from=2026-10-01&to=2026-10-21'` and paste the output here; if the real 1C field names differ from the task table, fix the structs in `internal/onec/client.go`.
- [x] 54 Content block rows for the home and hotel pages [50] (needs citypark-modern task 16)

## Content from the old site
- [x] 55 Hotel guest information and room texts from the old site [48, 54]
  - Owner: confirm the guest information is current (rules ПП № 1085 are from 2015, the category certificate in the old text expired in 2019).
  - Assertions in `internal/content/seed_test.go` and `internal/room/room_test.go` were updated for the filled texts (approved by the owner).
- [x] 56 Room summary [55] (needed by citypark-modern task 24 and citypark-admin task 18)
- [x] 57 Room photo gallery [56] (needed by citypark-admin task 19 and citypark-modern task 25)

## Payment
- [x] 58 Moneta payment URL [30] (needed by citypark-modern task 26)
  - Owner check: with the demo shop's real `MONETA_ID`/`MONETA_SECRET`, open `redirectUrl` from a `POST /orders` and see the payment form, not a signature error.

## Delivery
- [x] 59 Delivery prices from the old site, free delivery threshold [16, 26]
  - Follow-up in citypark-modern: read `price` and `freeFrom` from `GET /delivery-prices` instead of `freeFrom: 500` in `src/entities/dish/model/delivery.ts`.

## iiko orders
- [x] 60 iiko delivery client [37]
- [x] 61 Order delivery time [27] (needed by citypark-modern task 28)
- [x] 62 Paid online orders go to iiko [30, 60, 61]
  - Owner check: set the real `IIKO_*` values (including `IIKO_TERMINAL_GROUP_ID` and `IIKO_PAYMENT_TYPE_ID`), pay an order in Moneta's demo shop and see it in iikoFront. Its comment should show the address, the time and the fee, and `orders.iiko_order_id` should be filled.

## Working hours
- [x] 63 Working hours from the database [27, 61] (needed by citypark-admin task 21 and citypark-modern task 29)
  - Owner: remove `WORKING_HOURS_START` and `WORKING_HOURS_END` from local `.env` files (they are no longer read). The hours are now edited with `PUT /working-hours`.

## Live orders
- [x] 64 Live order events over WebSocket [29, 63] (needed by citypark-admin task 22)

## Online payment only
- [x] 65 Online payment only [64] (needed by citypark-admin task 23 and citypark-modern task 31)

## Customer accounts and Telegram Mini App
- [x] 66 Order ownership migration [65]
- [x] 67 Order contact and ownership safety [66]
- [x] [68 Customer identities and optional phones](68-customer-identities.md) [67]
- [x] [69 Opaque customer sessions](69-customer-sessions.md) [68]
- [x] [70 SMTP and single-use email tokens](70-customer-email-tokens.md) [69]
- [x] [71 Verified email registration and sign-in](71-verified-email-auth.md) [70]
- [x] [72 Customer password recovery](72-customer-password-reset.md) [71]
- [x] [73 Google authorization start](73-google-authorization.md) [69, 71 (shared rate-limit helper)]
- [x] [74 Google completion and explicit linking](74-google-completion.md) [73]
- [x] [75 Telegram Mini App authentication](75-telegram-authentication.md) [69, 71 (shared rate-limit helper)]
- [x] [76 Transactional customer account merge](76-customer-account-merge.md) [68, 69, 75]
- [x] [77 Two-sided Telegram account pairing](77-telegram-account-pairing.md) [76]
- [x] [78 Linked methods and linking integration](78-customer-linked-methods.md) [74, 77]

Release sequence and future numbered tasks: [CUSTOMER_ACCOUNTS.md](CUSTOMER_ACCOUNTS.md).

## Automatic paid orders
- [x] [79 Automatic paid orders and one staff Telegram chat](79-automatic-paid-orders.md) [62, 64, 65, 78] (needed by citypark-admin task 24)

- [x] [80 Category descriptions and ordering times](80-category-settings.md) [79]
  - Full Go suite, build, vet and formatting pass. Coverage: catalog 88.8%, iiko 93.7%, app 99.4%, apidocs 100%.

## Dish ordering blocks
- [x] [81 Persistent dish ordering blocks](81-dish-ordering-blocks.md) [80] (needed by citypark-admin task 26 and citypark-modern task 42)
  - Add `is_order_blocked` to products (default false); preserve it through iiko syncs. Blocks apply to the whole dish until manually removed.
  - Expose `isOrderBlocked`; compute `isAvailableForOrder` from the manual block and existing product/category schedules. Unblocking must not override schedules; blocked dishes remain in public menu responses.
  - Add admin-only `PUT /products/{id}/ordering-block` with required boolean `isOrderBlocked`, returning the updated product; follow existing validation and error conventions.
  - Reject blocked dishes during order creation, including duplicate-order retries before returning a payment link, with a Russian error identifying the dish. Existing placed orders and payments remain unchanged.
  - Update OpenAPI and `docs/API.md`. Test block/unblock, sync persistence, schedule interaction, permissions, invalid requests, missing products, direct order rejection and duplicate retries; run required backend checks against the existing database.
  - Build, vet, formatting and serial full suite pass; catalog 88.3%, order 90.9%, iiko 93.7%, apidocs 100%.

## MONETA Assistant correction
- [x] [82 Correct MONETA Assistant integration](82-moneta-assistant.md) [81]
  - Implementation and protocol tests added; validation blocked: TEST_DB_DSN from .env.development refuses connections at host.docker.internal:5433 (2026-10-31). Per AGENTS.md, stopped without starting a database, ticking this task or committing. Moneta and config tests pass; database-dependent tests, coverage and real demo payment remain unverified.
  - Added requested Python Pay URL simulator with order-ID CLI, signed amount lookup, explicit amount override and dry run; six isolated Python tests pass. No real payment callback was sent. Existing backend database-validation block remains.

## iiko order diagnostics
- [x] [83 iiko order error diagnostics](83-iiko-order-error-diagnostics.md) [62, 79]
  - Implemented exception-message fallback and structured failed-attempt diagnostics; pickup/courier mapping and retry behavior are unchanged. Build, vet, formatting, package tests and coverage pass: iiko 94.1%, app 98.8%.
  - Completion blocked (2026-10-31): the serial full suite fails at the unchanged `internal/order/check_test.go:TestPayGET` (expects 200 SUCCESS and a paid order, receives 400 FAIL with missing operation ID/amount). Reproduces in isolation; the order package does not depend on the changed iiko/app packages. Left task 82 untouched, task 83 unchecked, and changes uncommitted until the required full suite passes. No real iiko request or replay of order 16 was made.

## MONETA callback test repair

- [x] [83b Repair MONETA GET callback regression test](83b-moneta-pay-get-regression.md) [82] (unblocks task 85 validation)
  - Corrected the GET success fixture and added missing/mismatched amount rejection tests. Targeted tests, uncached serial full suite, build, vet and formatting pass; order coverage 91.6%. Task 85 remains separate.

## Promo codes

Implementation plan: [Promo codes](PROMOCODES.md). Planned only; existing blockers remain unchanged.

- [x] [84 Promo RMS contract](84-promo-iiko-contract.md) [83]
  - Plan revised (2026-10-31): use one configured RMS flexible-sum discount with saved eligible positions. Owner accepts different iiko per-line rounding; total discount and food payment must match exactly. The earlier exact-line-mapping blocker is superseded. Task 84 remains unchecked pending its revised documentation/fixture checks; restaurant setup and authorized total reconciliation remain release requirements. See [IIKO_PROMOCODES.md](IIKO_PROMOCODES.md).
- [x] [85 Promo campaign persistence](85-promo-campaign-store.md) [84]
  - Added campaign schema/store, normalized immutable codes, validated targeting, transactional replacements and shared pricing locks. Shared database cleanup now resets campaigns.
  - Previous TestPayGET validation blocker resolved by task 83b. Formatting, build, vet, full serial suite and fresh database/coverage tests pass (2026-10-31): promo 94.0%, testutil 83.1%.
- [x] [86 Promo campaign admin API](86-promo-campaign-api.md) [85]
  - Added admin-only list/get/create/update with transactional writes, exact validation/conflict messages and app wiring; API.md/OpenAPI include all four routes and captured examples. Auth, CRUD, disable, invalid requests and database-error tests pass. Formatting/build/vet/full serial suite pass; coverage: promo 95.9%, app 98.8%, apidocs 100%.
- [x] [87 Promo pricing and quotes](87-promo-pricing-quotes.md) [85]
  - Added checked integer promo calculation, proportional largest-remainder allocation and public private/no-store quotes using a repeatable catalog/campaign snapshot. Quotes merge duplicates, enforce fresh availability, price delivery after discount and create no orders/customers/payment links. API.md/OpenAPI include captured examples and errors. Formatting/build/vet/full serial suite pass; promo coverage 96.6%, order 92.1%, apidocs 100%.
- [x] [88 Promo order snapshots and payments](88-promo-order-snapshots.md) [87]
  - Persisted campaign/monetary snapshots and per-line discounts/eligibility, including zero-allocation eligible lines; historical backfill defaults to no promo. New orders validate expected totals before writes; retries match normalized code and retain saved pricing. Payments use discounted food plus delivery; composition edits return 409. Migration rollback refuses to discard promo snapshots. Updated response schemas/examples and exact-field tests for the new contract. Formatting/build/vet/full serial suite pass; order coverage 91.2%, apidocs 100%.
- [x] [89 Promo RMS and staff integration](89-promo-order-integrations.md) [84, 88]
  - Added optional validated RMS UUID, new-order configuration guard, saved-eligibility RMS discount mapping, stable position IDs across retries and promo totals in staff messages. Original prices/quantities and food-only iiko payment are preserved; zero discount omits RMS; failed paid dispatch alerts without undiscounted fallback. Missing configuration leaves no-code checkout and pending snapshot retries usable. README/env/API docs describe setup and release acceptance. Formatting/build/vet/full serial suite pass; coverage: app 98.3%, config 100%, order 91.1%, iiko 94.1%, apidocs 100%. No live orders/payments/messages sent; campaigns must remain disabled until authorized restaurant acceptance.

- [x] [90 Global promo-code switch](90-global-promo-switch.md) [Backend tasks 51 and 89]
  - Formatting, build, vet, full serial suite and coverage pass: settings 92.7%, order 91.2%, apidocs 100%. Live payment and iiko checks were not performed.

## Delivery settings

- [x] [91 Delivery information settings](91-delivery-settings.md) [backend90]
  - Added singleton migration, public GET/admin PUT, strict validation, app wiring and API/OpenAPI documentation. Town tariffs and order pricing remain independent.
  - Formatting, build, vet and serial suite pass with `go test -p 1 -skip '^TestPromoConfiguration$' ./...`. Owner explicitly authorized skipping the existing promo failure (2026-11-01); the unfiltered suite still fails only that test because the global promo switch is disabled. No test code was skipped or weakened permanently.
  - Coverage with the same approved exclusion: deliverysettings 100%, app 98.3%, apidocs 100%. No live settings writes, orders, payments or notifications performed.

## Monitoring

- [x] [93 Sentry backend monitoring](93-sentry.md) [92]
  - SDK implementation, formatting, build, vet, full serial suite and coverage pass: monitoring/config 100%, httpx 89.8%, app 98.4%. Optional middleware is inside existing recovery, unexpected errors capture once and group by normalized route; privacy tests cover event/span redaction and isolated request hubs.
  - Owner restarted the real backend; CITYPARK-GO-1 confirms the returned-error capture with readable Go file/function/line frames. Trace 8409f2e72c634806a9182b324130a770 connects Next.js, outbound HTTP and Go, with both error events. Temporary trigger removed from source; owner restarted the clean build and verified the former route returns 404 while health returns 200. No live orders/payments/notifications generated. Production rollout remains a separate approval step; see docs/SENTRY.md.

## Production content

- [x] [94 Production content snapshot](94-production-content-seed.md) [93]
  - Exported public data and 77 uploads from the read-only source. Bundle/schema/checksum validation, repeat restore, excluded data preservation, roundtrip equality, identity advancement and failed-restore rollback pass. Formatting, build, vet and full serial tests pass; command coverage 76.4% (cmd exempt from internal coverage threshold). No production restore performed.

## Payment retry

- [x] [95 Payment retry for unpaid orders](95-payment-retry.md) [backend88–90; backend94]
  - Added owner-only retry endpoint, customer eligibility metadata and shared same-day/opening-hours checks for retry and Moneta CHECK; saved prices and delayed payment confirmations are preserved. Website and Mini App session wiring verified without live payments or notifications.
  - Formatting, build, vet, full serial suite and coverage pass: order 92.0%, app 98.9%, apidocs 100%. Test database is available; previous blocker resolved. API/OpenAPI updated. Corrected task text to preserve the existing invalid-ID 404 behavior. Website UI remains website task 54.

## My addresses

Implementation plan: [My addresses](MY_ADDRESSES.md). Tasks 96–98 form one backend release unit; do not deploy an intermediate migration without metadata-aware account merging.

- [x] [96 Saved-address schema and read model](96-address-book-model.md) [backend95]
  - Saved-address schema/read model and metadata-safe rollback complete. Content tests use isolated migration-seeded schemas. Formatting/build/vet and fresh full serial suite pass (2026-11-05); coverage: address 89.7%, hotel 91.5%, news 94.3%, room 95.2%, testutil 81.3%.
- [x] [96b Transactional saved-address creation and editing](96b-address-book-writes.md) [backend96]
  - Owner-locked transactional create/deduplication and immutable-address editing complete. Ownership, legacy collisions, concurrent creates, write/commit rollback and historical snapshots tested. Formatting/build/vet and fresh full serial suite pass; address coverage 91.5% (2026-11-05).
- [x] [96c Address defaults, deletion and legacy compatibility](96c-address-book-defaults.md) [backend96b]
  - Owner-locked default selection/deletion and service-backed legacy writes complete; staff access, shared IDs, metadata and order history preserved. Concurrent/default rollback and production wiring tested. Formatting/build/vet and fresh full serial suite pass; coverage: address 93.4%, app 98.9% (2026-11-05).
- [x] [97 Structured customer address-book API](97-customer-address-api.md) [backend96c]
  - Five owner-scoped saved-entry routes, strict bounded JSON, private/no-store auth outcomes and sanitized unexpected errors complete. API/OpenAPI examples captured from tests; legacy shared-ID routes preserved. Formatting/build/vet and fresh full serial suite pass; coverage: address 96.0%, app 98.9%, apidocs 100% (2026-11-05).
- [x] [98 Preserve saved addresses during account merge](98-address-book-account-merge.md) [backend97]
  - Metadata-aware transactional merge preserves association IDs, names, structured/review state and creation times; deterministic duplicate/default policy, row-count guards, rollback and owner-lock serialization tested. Formatting/build/vet/full serial suite and app customer-linking integrations pass; coverage: address 96.3%, customer 80.5% (2026-11-05).
- [x] [99 UUID as the MONETA transaction id](99-moneta-uuid-transaction-id.md)
  - New `orders.payment_uuid` is sent as `MNT_TRANSACTION_ID`; callbacks and CHECK find orders by it, old numeric ids are rejected; `orderId` in the API is unchanged. Formatting/build/vet and full serial suite pass; coverage: moneta 100%, order 91.9%, app 98.9% (2026-11-05). Deploy together with citypark-modern task 60.
- [x] [100 MONETA CHECK diagnostics and Sentry reports](100-moneta-check-diagnostics.md) [93, 99]
  - Every CHECK logs one `moneta check` line (Info on success, Warn on failure, no signature); each failed CHECK sends one Sentry warning grouped by a fixed reason, and `scrub` lets only the nine allow-listed reasons through. `PaymentCheck` returns a `CheckOutcome`; HTTP responses are unchanged. Formatting/build/vet and full serial suite pass; coverage: order 92.1%, monitoring 100%, app 98.9% (2026-11-05).

## Telegram proxy

- [x] [101 Telegram-only SOCKS proxy](101-telegram-socks-proxy.md) [100]
  - Verification blocked: the configured TEST_DB_DSN database at host.docker.internal:5433 refuses connections. Existing implementation remains unchecked until all required checks pass.
  - Implemented optional Telegram-only SOCKS5 transport, validated configuration, docs and fake SOCKS tests. Formatting/build/vet and targeted config/Telegram tests pass. Completion blocked (2026-11-06): TEST_DB_DSN from .env.development refuses connections at host.docker.internal:5433; full suite and app coverage cannot pass. Per AGENTS.md, stopped without starting a database, ticking the task or committing.

- [x] [102 Address recipient contacts](102-address-recipients.md) [97, 98]
  - Recipient fields persisted per association, normalized and required for writes; migration and API/OpenAPI updated. Full serial Go suite, build, vet and formatting pass; address coverage 96.3%. Coordinate deployment with website task 69.

## Saved cards

- [x] [103 Saved cards through MONETA checkout](103-moneta-saved-card-checkout.md) [99, 100]
  - Subscriber-aware hosted redirects implemented for authenticated creation, duplicate responses and owner-authorized retries; guest signatures remain compatible. API/OpenAPI updated. Formatting, build, vet and full serial suite pass; coverage: moneta 100%, order 92.1%, app 98.9%, apidocs 100%. MONETA demo acceptance remains required before production release; no financial transactions or deployment performed.

## Full dish descriptions

- [x] [104 Full dish descriptions](104-dish-full-description.md)
  - Completed (2026-11-06). Formatting, build, vet and full serial suite pass; catalog 88.1%, iiko 94.1%, apidocs 100% coverage. After the owner restarted the backend, all four real-backend browser flows pass at 390/1440 px in both themes: save/reload, clear, network-error draft preservation, public dish rendering, menu-card exclusion and ordinary-description fallback. The original dish HTML was restored; no orders or payments created.

- [x] [105 Delivery-town regions](105-delivery-town-regions.md)
  - Migration, persistence, API/OpenAPI, production seed compatibility and regressions implemented. Formatting/build/vet and full serial Go suite pass; deliveryprice coverage 93.8%. Existing towns remain RU-KDA for manual reassignment. Deploy before admin 33 and website 72.

- [x] [106 Implement 1C booking client](106-hotel-booking-client.md) [1C tasks 01–02]
  - Completed (2026-11-22): prerequisites 1C 01–02 are ticked, with the owner-approved Designer baseline exception and runtime limits recorded in the 1C acceptance review. Added frozen availability/create/lookup DTOs and authenticated client, integer-kopeck wire encoding, strict bounded responses, 15-second timeout, disabled redirects, sanitized typed errors and original-key recovery for uncertain creation outcomes.
  - Booking defaults to disabled; enabling validates independent booking credentials, service URL, SMTP settings and production HTTPS. Reporting configuration is unchanged. Formatting, build, vet and the full serial suite pass against the configured test database; hotelbooking coverage 99.1%, config 100%. Named client/config scenarios pass using local HTTP fakes. No live 1C calls, bookings, email or deployment; public booking API/wiring remains task 107.
  - Live integration correction (2026-11-22, website 73): development 1C availability returns 200/true with a leading UTF-8 BOM (`EF BB BF`), which the original Go client rejected as public quote 503. Accept one leading BOM only at the bounded HTTP response boundary, retaining strict JSON/stay validation and immutable stored JSON. Success/replay/lookup/error and malformed-response regressions pass. After owner restart, the public quote returns 200/available with 2 × 4500 = 9000 RUB; live website creation/recovery and SMTP delivery also pass. Formatting/build/vet/full serial suite pass; hotelbooking coverage 95.5%. Restored the documented disabled `.env.example` default (active runtime `.env` remains enabled). Website fixture inspection/cleanup is tracked in its task 73 report; no production deployment.

- [x] [107 Expose hotel booking API](107-hotel-booking-api.md) [backend 106; 1C task 01]
  - Completed (2026-11-22): public context-bound quotes/create/recovery, Moscow calendar/capacity/contact validation, checked admin-rate snapshots, stable idempotency, persistent shared quotas and trusted-proxy handling. Migration 40 persists quotes/attempts/leases/outbox; multi-process recovery retains the original key/payload and confirmation/email insertion is atomic. Pending responses never claim failure or confirmation before an authoritative committed result.
  - Added cancellation-aware application worker, leased SMTP retries/backoff, sanitized booking logs and operational monitoring guidance; API/OpenAPI match captured handler examples. Formatting, build, vet, full serial Go suite and booking race tests pass. Coverage: hotelbooking 95.5%, app 98.9%, config 100%, logging 95.1%, testutil 81.3%. Fresh-schema migration rollback/reapply and content-replacement independence pass. Fixed synchronization of the existing client recovery test counter without changing assertions.
  - Backend acceptance uses the configured test database and local 1C/SMTP fakes, including concurrent creation, uncertain commit recovery, local confirmation transaction rollback, context isolation, rate limits and outbox lease/retry scenarios. Booking remains disabled by default. No live 1C bookings, emails or deployment; website integration/browser acceptance remains task 73 and production activation remains a separate release step. Existing owner-approved 1C acceptance limits remain recorded in its review.

## Dish visibility

- [x] [108 Import dish visibility from iiko](108-dish-visibility.md) [104]
  - Added migration 38, item-level sync, Product.isHidden and availability/ordering enforcement, preserving staff edits and historical orders/payments. API/OpenAPI updated. Formatting/build/vet and full serial coverage suite pass: catalog 88.1%, iiko 94.1%, order 92.1%, apidocs 100%. Targeted checks pass after final regression refinements. No live sync, orders, payments or deployment performed. Deploy before website 74/admin 37.

## Shared dish images

- [x] [109 Preserve shared dish images](109-shared-dish-images.md) [108]
  - Migration 39 preserves image rows and allows shared URLs per product; sync keeps stable associations and removes stale associations independently while preserving manual images. Catalog read, repeat-sync, cleanup, rollback and database-error regressions pass. Formatting/build/vet and fresh full serial suite pass; iiko coverage 95.1%. No live sync or deployment performed; deploy backend/migration together and sync the menu to restore missing images.

## Restaurant page content

- [x] [115 Seed restaurant page content](115-restaurant-content.md)
  - Migration 48 adds 32 blocks. API filtering, seed validation, rollback, and production bundle restore pass.
    Formatting, build, vet, and the full serial PostgreSQL suite pass. Coverage is content 96.5% and apidocs 100%.

## Yandex ID

- [ ] [110 Yandex ID sign-in](110-yandex-sign-in.md)
  - Yandex integration and migration tests pass. The serial suite against PostgreSQL still fails in `config` and `hotelbooking`. The `TestBookingConfig` failure also reproduces before the Yandex changes.

## iiko stop list

- [ ] [111 Sync iiko dish stop-list status](111-iiko-stop-list.md)
  - The iiko client and PostgreSQL snapshot tests pass. Formatting, build, and vet pass. The full serial suite still fails in `config` and `hotelbooking`.

- [ ] [112 Receive iiko stop-list updates](112-iiko-stop-list-webhook.md) [backend 111]
  - The webhook receiver, worker, and PostgreSQL tests pass, including setting and clearing the saved marker with a simulated stop list. The full serial suite still fails in `config` and `hotelbooking`. Live iiko delivery requires deployment and webhook registration.

- [ ] [113 Approve paid orders before iiko submission](113-iiko-order-approval.md)
  - Verified migration 45 and the approval workflow against PostgreSQL. The app, order, iiko, and apidocs packages all pass with over 90% statement coverage. The full backend suite still has failures in the unchanged config and hotelbooking packages.

## Hotel booking staff email

- [x] [114 Email hotel booking alerts to staff](114-hotel-booking-staff-email.md) [106, 107]
  - Added migration 47 and independent staff email delivery using the current site contact address. Restored startup validation for enabled 1C booking settings. Formatting, build, vet, the full serial suite, migration rollback and reapply, and staff email and Telegram integration tests with the race detector pass. Coverage for changed packages is hotelbooking 93.0%, app 91.7%, config 98.4%, and testutil 81.3%.
