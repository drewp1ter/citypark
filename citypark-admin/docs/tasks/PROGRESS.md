# Progress

## Homepage menu
- [x] [31 Homepage menu editor](31-homepage-menu.md) [admin30; backend92]
  - Check (305 tests), build and all five homepage-menu Playwright tests pass against the configured backend. Verified real save/reload, category/dish ordering, maximum selection, search, stale IDs, loading/retry, pending/field/transport errors, preserved drafts and navigation protection at 390/1440px in both themes. Original homepage configuration restored; no orders or payments.

Take the first unchecked task. Tick it only when every "Done when" command passes. The numbers in brackets are the
tasks it depends on. A task that needs a citypark-go task says so; check `../citypark-go/docs/tasks/PROGRESS.md` and
stop if that task is not ticked.

## Foundation
- [x] 01 Project scaffold
- [x] 02 Typed API client and token storage [01]
- [x] 03 Sign-in, access guard and app shell [02]

## Operations
- [x] 04 Delivery prices [03]
- [x] 05 Order history [03] (needs citypark-go task 42)
- [x] 06 Free rooms (read only) [03]
- [x] 07 Menu (read only) and the sync button [03] (needs citypark-go task 43)

## Shared editors
- [x] 08 Image field (upload, alt text, focal point) [02] (needs citypark-go task 45)
- [-] 09 Dish photos REMOVED: dish photos come from iiko
- [x] 10 Rich text editor [01]

## Content
- [x] 11 Rooms [08, 10] (needs citypark-go task 48)
- [x] 12 News [11] (needs citypark-go task 49)
- [x] 13 Page content (home and hotel) [08, 10] (needs citypark-go tasks 50, 54)
- [x] 14 Site settings (contacts) [11] (needs citypark-go task 51)
- [x] 15 Hotel prices [14] (needs citypark-go task 52)

## Reports and shipping
- [x] 16 Hotel reports [03] (needs citypark-go task 53)
- [x] 17 Docker image and deployment notes [16]
- [x] 18 Room summary field [11] (needs citypark-go task 56)
- [x] 19 Room photo gallery [11, 18] (needs citypark-go task 57)

## Delivery
- [x] 20 Free delivery threshold [04] (needs citypark-go task 59)
- [x] 21 Working hours on «Доставка» [20] (needs citypark-go task 63)

## Live orders
- [x] 22 Live orders [05] (needs citypark-go task 64)

## Online payment only
- [x] 23 Online payment only [22] (needs citypark-go task 65)

## Automatic paid orders
- [x] [24 Remove manual order confirmation](24-remove-order-confirmation.md) [23] (needs citypark-go task 79)

- [x] [25 Category descriptions and ordering schedule](25-category-settings.md) [24; backend80]
  - `npm run check`, `npm run build`, and `npm run e2e -- e2e/menu.spec.ts` pass against the updated backend. The live flow restores the original category schedule.

## Dish ordering blocks
- [x] [26 Admin dish ordering switch](26-dish-ordering-switch.md) [25] (needs citypark-go task 81)
  - Regenerate API types and add a labelled “Заблокировать заказ” switch to each dish row using `PUT /products/{id}/ordering-block`.
  - Show the persistent manual block separately from schedule-based unavailability. Disable the switch while saving, report success/failure and refresh menu data after success.
  - Test block/unblock, failed saves and state refresh on mobile and desktop; run required admin checks and the menu flow against the updated backend.
  - API types regenerated; check (274 unit tests), build and menu e2e pass, including save failure and restored block/unblock fixtures. Optional QA_PUBLIC_BASE_URL runs the public blocked-dish flow while the fixture is blocked.

## Promo codes

Implementation plan: [Promo codes](../../../citypark-go/docs/tasks/PROMOCODES.md). Planned only; existing blockers remain unchanged.

- [x] [27 Promo campaign management](27-promo-campaigns.md) [admin26; backend86]
  - Added campaign creation/editing/disabling, searchable independent targets and explicit Moscow schedules with preserved form errors. API generation, check (294 unit tests), build and four real-backend Playwright flows pass at 390/1440 px in both themes with a non-Moscow browser timezone. All test campaigns are disabled.
- [x] [28 Promo order breakdown](28-promo-order-details.md) [admin27; backend89]
  - Previous backend 503 blocker resolved after owner configuration (2026-10-31). Added stored subtotal/code/discount/food total and line discounts without changing no-code presentation or subtracting discounts twice. API generation, check (294 unit tests), build and four real-backend promo-order flows pass at 390/1440 px in both themes, covering capped discounts, pickup/delivery, immutable snapshots after campaign edits, legacy display and live totals. Test campaigns are disabled; test orders remain unpaid. No payment callback, real charge or iiko order was sent.

- [x] [29 Global promo-code switch in settings](29-global-promo-switch.md) [Backend task 90 and admin task 28]
  - API generation, check (296 tests), build and settings Playwright flow pass against the restarted backend. The original switch value was restored.

## Delivery settings

- [x] [30 Editable delivery information](30-delivery-settings.md) [admin29; backend91]
  - Add cooking text and outskirts label/range editing to «Доставка»; reuse existing town price/threshold controls.
  - API generation, check (303 tests), build and delivery-settings Playwright flow (5 tests) pass. Verified 390/1440 px, both themes, real saves/reloads, field errors, pending/transport failures, dirty refetch preservation, loading/retry, working-hours visibility, city search and tariff dialog. Owner-authorized settings writes restored original values; no orders or payments.

## Full dish descriptions

- [x] [31 Full dish descriptions](31-dish-full-description.md)
  - Completed (2026-11-06). Generated API types, editor, URL selection and browser acceptance script implemented; check (306 tests) and build pass. After the owner restarted the backend, all four real-backend browser flows pass at 390/1440 px in both themes: save/reload, clear, network-error draft preservation, public dish rendering, menu-card exclusion and ordinary-description fallback. The original dish HTML was restored; no orders or payments created.

## Mobile time input

- [x] [32 Fix time-field keyboards on mobile](32-mobile-time-input.md)
  - Check (306 tests), build and all five menu/working-hours Playwright tests pass. At 390 px, time fields request the text keyboard; save/reload, category `24:00`, empty limits and invalid working-hours ordering verified. Original settings restored.

- [x] [33 Delivery-town regions](33-delivery-town-regions.md)
  - Implemented dropdown, list labels, generated API types and regression coverage. Check (307 tests) and build pass. After the backend restart, all six real-backend delivery-price browser tests pass in light/dark themes: create, duplicate rejection, region edit/reopen persistence, validation draft preservation and mobile cards. Temporary towns deleted; existing towns remain RU-KDA. Deploy backend task 105 first.

- [x] [34 Styled region select](34-region-select.md)
  - Replaced native select with HeroUI v3 Select/ListBox and field errors. Check (307 tests), build and six real-backend browser tests pass in both themes, including region persistence and mobile cards. Visually verified the open menu at 390 px in dark theme and keyboard selection; no existing town regions changed.

- [x] [35 Remove town description input](35-remove-town-description-input.md)
  - Removed description input from create/edit dialog; existing API values preserved when editing other fields. Check (307 tests), build and six real-backend delivery-price browser tests pass in both themes and mobile layout.

## Admin PWA

- [x] [36 Admin PWA](36-admin-pwa.md)
  - Check (307 unit tests), production build, five production PWA browser tests and five real-backend authentication flows pass. Verified offline fallback/retry, cache ownership cleanup and install controls at 390/1440px in both themes. Physical Android/iPhone/iPad and desktop browser installation was not available in this environment and remains a manual deployment check. No backend changes or admin data writes.

## Dish visibility

- [x] [37 Show iiko dish visibility to staff](37-dish-visibility.md) [backend 108]
  - Implementation, regenerated API types, check (308 unit tests), production build and four isolated visibility browser tests pass at 390/1440px in light/dark themes (2026-11-17). Hidden dishes remain searchable/editable with a read-only iiko status.
  - Owner-started backend is reachable. Four real-backend browser flows pass at 390/1440px in both themes: sign-in, all 259 dishes retained, search and description editor access. Live data has no individually hidden dishes; isolated browser tests cover hidden labels, retained staff controls and simultaneous manual blocks. Only sign-in and read requests were sent; no catalog writes/syncs, orders, payments or deployment performed.

## Restaurant page content

- [ ] [41 Edit the restaurant page](41-restaurant-content.md) [backend 115; website 77]
  - Checks and production build pass. The Playwright save-and-reload flow is pending because the configured API refuses connections.

## iiko stop list

- [x] [38 Mark dishes and categories on the iiko stop list](38-iiko-stop-list-markers.md) [backend 111]
  - API type generation, admin checks, build, and four isolated browser tests pass. The live menu loaded and searched all 259 dishes at 390 and 1440 px in both themes. The live catalog had no stop-listed dishes. Isolated tests verified dish markers, category counts, search, and sync refresh.

- [x] [39 Refresh stop-list markers while the menu is open](39-refresh-stop-list-markers.md) [backend 112]
  - Admin checks, build, and four isolated browser tests pass. Foreground polling fetched products again from the running backend at 390 and 1440 px in both themes. The isolated tests verified that updated markers appear without reloading the page.

- [ ] [40 Review paid orders before sending to iiko](40-iiko-order-approval.md) [backend 113]
  - Admin checks, build, and isolated browser checks at 390 and 1440 px pass. The live approval filter returned no orders awaiting approval at either width. Live drawer and submission acceptance remain pending an eligible test order.
  - Updated the drawer layout so kitchen comments fit without horizontal scrolling and the approval button stays in the footer. The simulated approval flow passed at 390 px, with footer positioning also checked at 1440 px. The configured backend was unreachable for live verification of this change.
