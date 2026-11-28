# Complete Starlit Sync UI correction

User requested all UI areas fixed after the initial dashboard refinement. Preserve soft pink identity, engine/auth/sharing behavior and both READMEs.

1. Reproduce shared dialog defects and audit all main form surfaces at 1440, 1024, 768 and 375 pixels.
2. Replace the layered inherited dark skin with one token-based theme covering all Bootstrap controls, tables, alerts, menus, date/tree widgets and responsive layouts. Add clear desktop navigation without removing existing mobile actions.
3. Fix the shared dialog template: named dialog, visible Close for closeable windows, bounded body scroll and persistent header/footer. Retain transclusion scope and original close/discard behavior.
4. Correct keyboard accordion triggers and missing form names in the affected templates; preserve models, IDs used by handlers, validation and API calls.
5. Re-run all existing UI/Go/Node checks, broader form/layout/keyboard checks, inspect screenshots, request source review, build and package, push and verify CI. Update the same source-backed session note.
