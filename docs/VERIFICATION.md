# Verification · 2026-11-28

- Go 1.27.4 Windows amd64; official upstream base v2.1.7.
- Node built-in unit tests: 5/5 passed.
- Go config, locations, API, assets and build package tests passed. First API compile required generated GUI assets; the initial parallel Windows API run hit temporary-directory cleanup races. Serial run (`-parallel 1`) passed and CI uses that mode.
- Embedded production GUI: 11/11 real headless Chrome checks passed, including startup, Turkish theme/favicons, Cancel, integer validation, custom settings, Save, folder direction/versioning, encrypted-folder restrictions transfer-unit preference, desktop alignment and mobile layout. See [UI report](ui-report.json).
- Real interoperability with the official Syncthing v2.1.7 Windows binary: 5/5 checks passed, including 1 MiB Unicode-name file SHA256, send-only/receive-only, remote version retention, and reverse two-way transfer. See [peer report](peer-report.json).
- Official peer archive SHA256: `3ce7da770f546a8d02b65b2e7ee31f2a3b8b7c3f990ede045590cca4172ecfe1` (matched GitHub release asset digest).
- Independent source review found uninitialized settings, fractional limits, and overly broad Save validation. Each was reproduced before correction; the Node and browser regressions now pass. Live favicon status was restored as well.
- Windows exe built with Starlit Sync product identity/icon and `noupgrade`; default paths point to StarlitSync, not Syncthing.
- No production configuration or FiveM resources were changed. Tests used temporary profiles and loopback. Native macOS, WAN/NAT, and large-tree endurance tests were not run.
- Linux and Windows CI is configured in `.github/workflows/starlit-sync.yml`; upstream release/admin automation remains restricted.
