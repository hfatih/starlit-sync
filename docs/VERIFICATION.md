# Verification · 2026-11-28

- Go 1.27.4 Windows amd64; official upstream base v2.1.7.
- Node built-in unit tests: 5/5 passed.
- Go config, locations, API, assets and build package tests passed. First API compile required generated GUI assets; the initial parallel Windows API run hit temporary-directory cleanup races. Serial run (`-parallel 1`) passed and CI uses that mode.
- Embedded production GUI, v2.1.7-starlit.2: **41/41 checks passed** with no JavaScript errors. Nineteen dialogs were tested at 1440, 1024, 768 and 375 px. Every settings/editor tab was checked at desktop and mobile sizes. Checks include native keyboard accordions, named fields, always-visible header/footer actions, header Close/discard, short-window navigation, long IDs/paths, alternate themes and the real authenticated login workflow. See [UI report](ui-report.json).
- Real interoperability with the official Syncthing v2.1.7 Windows binary: 5/5 checks passed, including 1 MiB Unicode-name file SHA256, send-only/receive-only, remote version retention, and reverse two-way transfer. See [peer report](peer-report.json).
- Official peer archive SHA256: `3ce7da770f546a8d02b65b2e7ee31f2a3b8b7c3f990ede045590cca4172ecfe1` (matched GitHub release asset digest).
- Independent source review found uninitialized settings, fractional limits, and overly broad Save validation. Each was reproduced before correction; the Node and browser regressions now pass. Live favicon status was restored as well.
- Windows exe built with Starlit Sync product identity/icon and `noupgrade`; default paths point to StarlitSync, not Syncthing.
- No production configuration or FiveM resources were changed. Tests used temporary profiles and loopback. Native macOS, WAN/NAT, and large-tree endurance tests were not run.
- Linux and Windows CI is configured in `.github/workflows/starlit-sync.yml`; upstream release/admin automation remains restricted.

## Complete UI correction

The Starlit theme is now standalone instead of importing and repeatedly overriding the upstream dark theme. It covers navigation, login, all shared dialogs, forms, sharing/password controls, tables, pagination, menus, alerts, logs, version trees and date controls. The original scope/transclusion and save/auth/sharing workflows are preserved. Advanced configuration's footer was moved outside its scrollable body; its sections use native keyboard-operable buttons. The previously missing local-change dialog title is translated directly in the template.

The expanded checks reproduced narrow QR/credits overflow, off-screen actions, unnamed controls, and keyboard defects before correction. Independent source review also caught short-sidebar scrolling and alternate-theme text spacing, now corrected. Authentication and theme changes restart the upstream GUI service; the integration harness waits for it and keeps the old page away from protected assets during the auth test.

The same 41-check embedded-interface suite runs in Linux CI using Playwright 1.62.0; the application itself has no new runtime dependency. Windows is checked locally with headless Chrome. Test fixtures, including one remote-file table and harmless confirmation previews, remain inside disposable profiles. No confirmation that deletes data or opens a mail/SMS application is accepted by the tests.
