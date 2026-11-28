# Starlight Files Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans for inline implementation. Review the completed feature with superpowers:requesting-code-review.

**Goal:** Make Starlit visually distinctive and make selective synchronization understandable and safe.
**Architecture:** A bounded authenticated local-list endpoint plus the upstream global-index endpoint feed an isolated Angular folder browser. A pure helper edits only a marked ignore block in the existing working copy. Existing save and direction models remain authoritative.
**Tech Stack:** Go standard library, AngularJS, Bootstrap, CSS, Node test runner and private headless Playwright.
**Spec:** ../specs/2026-11-28-starlight-files.md

## Constraints and review focus

No runtime dependencies or production profile changes. Keep MPL-2.0. Test traversal/symlink escapes, ignore metacharacters/custom escapes, ordered negations, stale asynchronous navigation, explicit existing network settings, and mobile scroll/keyboard behavior.

- [x] Write failing tests for literal selected exclusions and safe local listing; implement lib/api/starlit_files.go and starlitFiles.js.
- [x] Add folder Files tab and dashboard shortcut, simple direction icons/explanation, local/shared views, breadcrumbs, loading/error/empty/limited states. Verify real Save and Cancel.
- [x] Integrate generated rose star logo and app icons, subtle static star background and matching rose panels; check small/short layouts.
- [x] Separate default listening/discovery ports, provide per-user Install-StarlitSync.ps1; verify stock and fork coexist and interoperate.
- [ ] Update EN/TR docs, review diff, run targeted Go/Node/browser/peer checks, build and package starlit.3, push and verify CI, record source-backed results.
