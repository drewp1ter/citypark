# Task 115: Seed restaurant page content

## Goal

Seed the 32 restaurant blocks with an additive migration and include them in the production content bundle.

## Depends on

Nothing.

## Read first

`docs/tasks/CONVENTIONS.md`, `migrations/00010_content_blocks_seed.sql`, and `internal/content/seed_test.go`.

## Files to create

- `migrations/00048_restaurant_content.sql`

## Files to change

- `internal/content/seed_test.go` checks the seed, public filter, and migration rollback.
- `seeds/production/snapshot.json` includes the seed so a content restore keeps the restaurant editor populated.
- `cmd/content-seed/main_test.go` checks the restored block count.
- `docs/API.md` and `internal/apidocs/openapi.yaml` document the page filter.

## Spec

Seed 32 `restaurant.*` blocks ordered as `Первый экран`, `Ресторан и летнее кафе`, and `Банкеты`. Use the
current Russian copy and four existing photos. Use the existing text, lines and image types and preserve all
existing blocks when applying or rolling back the migration.

## Tests

- `TestRestaurantSeedBlocks` checks the public page filter, count, grouping, and sample title and photo.
- `TestRestaurantContentMigration` checks apply and rollback against an isolated schema with an edited home block.
- `TestProductionBundle` verifies restore and export with the new blocks and asset checksums.

## Done when

Run the backend build, vet, serial PostgreSQL suite, and coverage checks from the conventions.

## Out of scope

SEO metadata, navigation labels, changes to other pages, and deployment.
