# Blog Layout Polish Design

## Goal

Polish four visible layout issues while preserving the current warm card-based visual style:

- The categories overview page feels empty below the five category cards.
- Sidebar call-to-action buttons on category detail and post detail pages are too large.
- The write page article information header exposes implementation wording such as "database field".
- The write page publishing check panel feels visually rough and unclear.

## Visual Direction

Use the approved "A" direction: keep the existing warm palette, rounded cards, and soft surfaces, but tighten hierarchy and spacing. The work should feel like a refinement of the current site, not a redesign.

## Categories Overview

After the category cards, add a two-column content area on desktop and a single column on mobile.

The primary column shows recent article previews grouped as a lightweight feed. It should reuse existing post data where possible and avoid adding new API requirements.

The secondary column contains a small writing entry card and concise category guidance. This fills the empty space while keeping the page useful and not visually heavy.

## Category Detail And Post Detail Sidebars

Make sidebar action buttons visually smaller and less dominant. Buttons in side cards should use a compact size instead of inheriting the large pill treatment used for primary page actions.

The post detail "return home" action should not sit alone inside a large empty card. It should be integrated as a compact secondary action alongside related navigation.

## Write Page

Change the article information panel header so it uses reader-facing language. Replace implementation wording such as "database field" with a phrase like "publish information" or "used for classification and display".

Rework the publish check panel into three clearer blocks:

- Suggestions: short writing tips based on selected category and content state.
- Checklist: compact status rows for title, category, tags, excerpt, and body.
- Publish summary: the category, tag count, and body paragraph count that will be submitted.

The panel should remain a sidebar on desktop and stack below the editor on mobile.

## Constraints

Keep the implementation scoped to Vue views and shared CSS. Do not change backend contracts unless a frontend-only solution is impossible.

Maintain responsive behavior for screens below 900px. Text must not overflow buttons, cards, or side panels.

## Verification

Run the frontend build after implementation. If practical, inspect the affected pages in the browser at desktop and mobile widths.
