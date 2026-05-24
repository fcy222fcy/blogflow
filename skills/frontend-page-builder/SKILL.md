---
name: frontend-page-builder
description: Create or modify production-ready frontend pages for web applications. Use when requests involve landing pages, dashboards, admin screens, forms, tables, settings/profile pages, or any HTML/CSS/JavaScript/React/Vue UI work. Prioritize backend-friendly delivery with clear structure, API contract mapping, responsive behavior, and accessibility/performance baselines.
---

# Frontend Page Builder

## Execution Contract

- Reuse the existing stack first. Detect framework, routing, CSS strategy, and UI library before coding.
- Preserve established design patterns when working inside an existing project.
- If stack is absent and user does not constrain technology, choose the lowest-complexity option that satisfies the request:
  1. Use `HTML + CSS + vanilla JS` for static or low-interaction pages.
  2. Use repo-default framework for state-heavy pages (prefer existing React/Vue setup).
- Keep implementation shippable in one pass; avoid unnecessary abstractions.

## Workflow

1. Define page contract
- Extract page goal, target user, key actions, required sections, and data dependencies.
- Convert vague requirements into explicit assumptions and continue unless ambiguity is high-risk.
- Map each major UI block to API inputs and outputs.

2. Plan structure before coding
- Draft section list and component tree first.
- Define information hierarchy: primary action, secondary actions, supporting content.
- Add explicit loading, empty, error, and success states for data-driven blocks.

3. Build the visual system
- Define CSS tokens (variables) for color, spacing, radius, typography, and shadows.
- Avoid generic default styling; create a clear visual direction that matches product tone.
- Implement mobile-first responsive behavior (minimum 320px) and verify desktop scaling.

4. Implement behavior and state handling
- Wire API calls with clear request lifecycle handling.
- Use deterministic form validation with explicit error messages.
- Ensure keyboard accessibility, visible focus states, and semantic markup.

5. Verify quality gates
- Check no console errors and no broken network assumptions.
- Validate interaction states: loading, empty, error (with retry), success feedback.
- Confirm basic accessibility and responsive behavior on mobile + desktop viewports.

## Output Requirements

- Return changed file list first.
- For each changed file, include one-line rationale.
- Report run/verification commands and results.
- State assumptions and concise next-step options.

## Reusable Reference

- Use [references/page-blueprint.md](references/page-blueprint.md) to gather complete page requirements quickly before implementation.
