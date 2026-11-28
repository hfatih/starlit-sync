# Starlit Sync Implementation Plan

> Execute in the existing isolated clone; the user requested immediate execution.

**Goal:** Deliver a real Syncthing fork with the Starlit pink theme and simpler configuration.
**Architecture:** Keep the upstream Go engine and native AngularJS state/save workflows. Add a selectable theme, two small native directives, and a safe build/launch path.
**Tech Stack:** Go 1.26.2+, AngularJS, Bootstrap 3, Node built-in test runner.
**Spec:** ../specs/2026-11-28-starlit-sync-design.md

## Constraints
No external project inside Beynim. Retain MPL and upstream module paths. No production changes or active desktop automation. Disable upstream binary upgrades.

## Review Focus
1. Cancel must not mutate saved configuration.
2. Unknown preset names must not change anything; exact custom limits must survive.
3. Existing encrypted folder types and sharing restrictions must stay intact.
4. First launch must use a separate config directory and GUI port.
5. Direction labels must explain remote deletions and local-only changes accurately.

## Tasks
1. Fork and isolate — retain upstream history, branch starlit from v2.1.7; write preset/default theme tests and observe failures.
2. Implement native controls and theme — starlitControls.js, small templates, editFolderModalView.html, settingsModalView.html, index.html, theme CSS/SVG and Turkish translations. Run Node tests and real browser checks.
3. Package and verify — safe build/launch scripts, CI, README; Go config/API tests and Windows build; review, commit, push starlit and set default branch. Record final evidence in Beyin.
