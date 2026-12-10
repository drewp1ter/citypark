# Task 77: Render editable restaurant page content

## Goal

Read restaurant blocks on the server and keep the current layout and bundled defaults.

## Depends on

Backend task 115.

## Read first

`docs/tasks/CONVENTIONS.md`, the installed Next.js image and caching docs, and
`src/entities/content/api/get-page-content.ts`.

## Files to create

- `src/entities/content/model/restaurant-blocks.data.ts` holds the bundled defaults.

## Files to change

- The content catalog and page type register `restaurant`.
- `src/pages/restaurant/ui/` renders the restaurant blocks in the existing sections.

## Spec

Load `getPageContent('restaurant')` once per page render. Use the existing 60-second
revalidation and the bundled defaults when a block or the whole API response is missing.
Bind the hero, facts, venue cards and banquet cards to their corresponding text and image blocks.
Use photo alt text and crop position in each placement and keep the existing layouts and links.

## Done when

Run `npm run check`, `npm run build`, and the restaurant QA flow at 390 px and 1440 px in both themes.
Verify bundled fallback and confirm that a saved edit reaches the page after cache revalidation.

## Out of scope

SEO metadata, navigation labels, changes to other pages, and deployment.
