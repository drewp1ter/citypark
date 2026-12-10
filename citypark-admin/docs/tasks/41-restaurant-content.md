# Task 41: Edit the restaurant page

## Goal

Expose the shared page content editor under Контент → Ресторан.

## Depends on

Backend task 115 and website task 77.

## Read first

`docs/tasks/CONVENTIONS.md`, `src/features/page-content/ui/page-content.tsx`, and `e2e/page-content.spec.ts`.

## Files to create

- `src/routes/_app/content/restaurant.tsx`

## Files to change

- The shared content editor and navigation add the restaurant page.
- The generated route tree and API types follow the route and backend specification.
- `e2e/page-content.spec.ts` verifies that changes persist and restores the original values.

## Spec

Reuse `PageContent` with `page='restaurant'` under `Контент → Ресторан`.
Use the shared block validation, upload, save, and unsaved-change behavior.
Set the public preview link to `/restaurant`.

## Done when

Run `npm run check`, `npm run build`, and `npm run e2e -- page-content.spec.ts` against the development backend.

## Out of scope

SEO metadata, navigation labels, changes to other pages, and deployment.
