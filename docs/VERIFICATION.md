# Verification · 2026-12-29

## v2.2.0-starlit.13

Windows amd64 build with Go 1.27.5 and `noupgrade`. Scope covers source review, Go formatting, JavaScript and PowerShell syntax, Turkish translation JSON, Git diff checks, compilation and ZIP integrity. No application runs, test suites, server launches, transfers, fault injection or performance measurements for this release. Earlier reports and screenshots describe earlier versions. Automatic repair, interruption recovery and selection on a real receiver remain unverified at runtime.

## v2.2.0-starlit.12

Windows amd64 production build with Go 1.27.5 and `noupgrade`. Scope covers source review, Go formatting, JavaScript syntax, Turkish translation JSON, Git diff checks, compilation and package integrity. No application launch, test runs, transfers, device connections, interruption simulations or benchmarks. Resumption, receipt reporting and behavior under filesystem or network failures remain unverified at runtime.

## v2.2.0-starlit.11

Windows amd64 production build with Go 1.27.5 and `noupgrade`. Scope covers source review, Go formatting, JavaScript syntax, Turkish translation JSON, Git diff checks, compilation and package integrity. The application stayed closed. No tests, outage simulations, network transfers, benchmark runs or recovery trials were performed. Actual durability, recovery and device delivery remain unverified.

## v2.2.0-starlit.10

Windows amd64 production build with Go 1.27.5 and `noupgrade`. Checks cover code review, Go formatting, JavaScript syntax, Turkish translation JSON, Git diff checks, compilation and package integrity. No application launch, tests, conflicting edits, sync or recovery trials, simulated interruptions, device transfers or benchmarks were performed. Runtime behavior, including crash recovery and remote delivery, remains unverified.

## v2.2.0-starlit.9

Windows amd64 production build with Go 1.27.5 and `noupgrade`. Scope covers code review, Go formatting, JavaScript syntax, Turkish translation JSON, Git diff checks, compilation and package integrity. The application stayed closed. No tests, approval, release, recovery or revert trials, or performance measurements were run. Behavior with real files and devices remains unverified.

## v2.2.0-starlit.8

Windows amd64 production build with Go 1.27.5 and `noupgrade`. Checks cover source review, Go formatting, JavaScript syntax, Turkish translation JSON, Git diffs, compilation and package integrity. Starlit remained closed. No automated tests, line selection or restore trials, live transfers, filesystem compatibility trials or benchmarks were run. Runtime behavior remains unverified.

## v2.2.0-starlit.7

Windows amd64 production build with Go 1.27.5 and `noupgrade`. Scope limited to code review, formatting, JavaScript syntax, Turkish translation JSON, Git diff checks, compilation and package integrity. The application was kept closed. No tests, backup or release simulations, restart trials or benchmarks were run for this revision.

## v2.2.0-starlit.6

Windows amd64 production build with Go 1.27.5 and `noupgrade`. Checks cover Go formatting, JavaScript syntax, Turkish translation JSON, source diffs, compilation and package integrity. Starlit was kept closed by request. No application tests, sync or recovery trials, or performance measurements were run. Earlier reports do not cover this revision.

## v2.2.0-starlit.5

Windows amd64 production build with Go 1.27.5 and `noupgrade`. This revision is limited to source review, formatting, syntax, compilation and package integrity checks. No application launch, automated tests, sync trials or performance benchmarks were run for this build.

## Previous builds

The reports and screenshots below describe earlier versions only.

**v2.2.0-starlit.4** adds per-folder automatic Git backups, file history and recovery of individual files or lines without a PR. The Windows amd64 build used Go 1.27.5 and `noupgrade`. Tests used synthetic files and disposable profiles. The Windows backup integration exercised a separate archive for each test under `K:\FivemYedek\StarlitSync`.

- All 55 [embedded browser checks](ui-report.json) passed without JavaScript errors. With no release folder selected, the test enabled backups, left the review screen, changed five adjacent settings and observed an automatic commit. It then [previewed a single line](screenshots/git-backups.png), restored just that line, restored the entire file and stopped automatic capture. A regression check also verifies that replacing a device object during a configuration refresh preserves its open panel.
- All nine [peer checks](peer-report.json) passed against official Syncthing v2.2.0 over loopback. A change originating on the other device triggered a local Git backup without a PR. Restoring one line propagated to the two-way test peer and left both release copies unchanged. Both [coexistence checks](coexist-report.json) passed. The two final synthetic archives passed `git fsck --full`.
- All 15 top-level local Git tests passed. They cover startup reconciliation, index notifications, duplicate suppression, ignored and missing files, binary and empty files, stale previews, missing backup volume, preserving unsaved-to-Git edits before restore and the existing review workflow. Windows lacked the privilege for the optional symlink subtest. A separate junction check passed.
- All 12 Node tests, the Windows resource test, API, Syncthing library and command, config, locations, assets, build and ignore packages and `go vet ./lib/starlitgit ./lib/api` passed. A disposable installation with `-NoShortcut` preserved the executable, both local Git guides and both Git screenshots.

The verification did not modify an installed profile, a production game server or a real FiveM folder. See [backup behavior and limits](LOCAL-GIT.md).

## Previous verification · 2026-12-29

**v2.2.0-starlit.3** adds individual line selection. Tests used the Windows amd64 build with Go 1.27.5, `noupgrade`, local Git and disposable profiles.

- All 54 embedded browser checks passed without JavaScript errors. In [the line picker](screenshots/local-git.png), selecting one of five adjacent settings survived inspecting another file. The proposed diff and the saved review contained only the intended change. The check also covered whole-file selection, a 375 px viewport, publication and rollback. A dashboard check initially timed out during a modal transition. It now waits for the editor to finish closing.
- All eight peer checks passed with official Syncthing v2.2.0 over loopback. The receiver got only the port change from 3010 to 3020. The other four settings and the Lua script remained pending. The test file was unchanged. A reviewed revert restored the original receiver file. Both coexistence checks passed.
- All 11 top-level local Git tests passed. Cases include CRLF, UTF-8 BOM, missing final newline, mixed additions and removals, partial file creation and deletion, invalid selections, stale input, approval and recovery. The optional Windows symlink subtest lacked the required privilege. The separate junction check passed.
- The 12 Node tests, build-resource test, config, locations, API, assets, build and ignore packages and `go vet ./lib/starlitgit ./lib/api` passed. Two initial Windows runs reported temporary directory cleanup errors. The local Git and API suites passed on rerun in separate temporary directories. A disposable install with `-NoShortcut` preserved the executable, guides and screenshot hashes.

Only disposable test directories were used. See [local review limits](LOCAL-GIT.md) for remote delivery and configuration validation.

## Previous verification · 2026-12-29

**v2.2.0-starlit.2** was built on Windows amd64 with Go 1.27.5 and `noupgrade`. The local review tests used Git 2.56.1.windows.2 and disposable Syncthing homes. No external Git host or production folder participated.

- All 54 embedded browser checks passed without JavaScript errors. The new flow opened an issue, linked a PR, compared a one-line config change, reloaded the board, published just the selected file and reviewed a revert. The API rejected an unauthenticated request and a Windows directory junction. The mobile layout was checked at 375 px.
- All seven peer checks passed with official Syncthing v2.2.0 over loopback. On the receive-only peer, `server.cfg` changed from port 3010 to 3020. The unselected Lua file stayed on the test side. A reviewed revert restored 3010 on the receiver and left the test folder at 3020. Both coexistence checks passed.
- The seven top-level Git tests passed, including Git object verification, no configured remotes, stale inputs, changed recipients, explicit deletion confirmation, binary and empty files, interrupted writes, recovery conflicts, issue history and a concurrent resume attempt. Windows denied the privilege needed for the optional directory symlink subtest. The separate junction test ran successfully.
- All 12 Node tests, the build-resource test, config, locations, API, assets, build and ignore packages passed. `go vet ./lib/starlitgit ./lib/api` passed. A disposable install with `-NoShortcut` preserved the executable, guides and screenshot hashes.

The tested flow verifies local publication and eventual file transfer. It does not establish atomic activation on a remote server, WAN performance, or game server behavior. See [local review limits](LOCAL-GIT.md).

## Previous verification · 2026-12-28

**v2.2.0-starlit.1** was built locally on Windows amd64 from `d1a75dd0` with Go 1.27.5 and `noupgrade`. This build merges [Syncthing v2.2.0](https://github.com/syncthing/syncthing/releases/tag/v2.2.0) and four upstream fixes for [dotted İ](https://github.com/syncthing/syncthing/commit/1b69230710f543435f5273eca6d05992b63a444a), [Windows ownership](https://github.com/syncthing/syncthing/commit/3118f565a6d529798a930e9aff9600bf139d172c), [internal paths](https://github.com/syncthing/syncthing/commit/7d3ae876bfa86248137a36a46eb75769a61ab91d) and [relative paths](https://github.com/syncthing/syncthing/commit/8b76c4faef178014f4898e484f8e100262715e04).

- All 12 Node tests and the Go build-resource test passed. The config, locations, API, assets, build, ignore, filesystem, model, versioner, protocol, discovery, SQLite and Syncthing command packages passed. Windows initially reported intermittent temporary directory cleanup failures. The full filesystem suite passed in a separate temporary directory. The model suite passed after adding a bounded retry for Windows directory removal in the SQLite test helper.
- All 53 embedded UI checks passed with zero JavaScript errors. The editor retains selections on failure, retries the settings write without resubmitting saved exclusions, handles older versioning settings and keeps a new folder paused when given an invalid ignore rule. The model tests also check that invalid edits preserve existing rules.
- All five peer checks passed against the official Syncthing v2.2.0 Windows executable. The official archive SHA-256 was `b1d231de3656f3f0160f0cac88c6652da8e568827971a7b418b2c07de3184315`. Both [coexistence checks](coexist-report.json) passed with independent profiles, identities and listeners.
- The executable and its Windows product metadata report the intended version. A test install under temporary LOCALAPPDATA with `-NoShortcut` preserved the executable SHA-256.

These checks used disposable profiles on loopback. Production folders, WAN operation, Linux and macOS were outside this local verification.

## Previous verification · 2026-11-29

- Release: **v2.1.7-starlit.3**, based on official Syncthing v2.1.7. Windows amd64 built with Go 1.27.4, Starlit Sync product name/icon, `noupgrade` and separate state directories.
- **12/12 Node tests** passed: bandwidth presets/validation, reversible exact-path selections, custom escapes, ordered advanced rules, inherited parent selections, rejection of ambiguous/duplicated blocks, and one compiled selection model for 1,000 rules and 3,000 lookups (about 9–15 ms locally; this is not a large-tree endurance benchmark).
- Build-resource regression passed with `go test build.go build_starlit_test.go`. Windows resource versions now use the explicit build version instead of independently deriving an upstream development version from Git.
- Config, locations, API, assets and build Go package tests passed with `-parallel 1`. Local-list tests cover nested Unicode paths, bounded 1,000-entry responses, traversal rejection, and root-escape links. The FIFO test runs on Linux/macOS; Windows can skip symlink creation if the OS does not permit it.
- **49/49 embedded UI checks passed**, no JavaScript errors. Nineteen dialogs at 1440/1024/768/375 px plus all editor/settings tabs, keyboard actions, short navigation, alternate themes and real authenticated login. New checks use real local files for Save/Cancel, ancestor selection and special-name paths; real shared-index browsing; delayed successful/failed ignore responses; and an actual HTTP reverse proxy mounted at `/mounted/`. Unauthenticated access to the file endpoint is rejected. [UI report](https://github.com/hfatih/starlit-sync/blob/f03c35bcc36e15c44a6ece2085a2a4377b4dc8e0/docs/ui-report.json).
- **5/5 real peer checks passed** against the verified official Syncthing v2.1.7 executable: mutual device trust, 1 MiB Unicode-named file SHA256, send-only/receive-only, remote version retention and reverse two-way transfer. [Peer report](https://github.com/hfatih/starlit-sync/blob/f03c35bcc36e15c44a6ece2085a2a4377b4dc8e0/docs/peer-report.json). Official archive SHA256: `3ce7da770f546a8d02b65b2e7ee31f2a3b8b7c3f990ede045590cca4172ecfe1`, matched the official release digest when downloaded.
- Simultaneous run passed with separate identities/API keys. Starlit used GUI **8385**, TCP/QUIC **22001**, both reporting no listener errors. Generated discovery settings use **21028** and a separate IPv6 group. The disposable official peer used 18484/23100 because the existing installed Syncthing already occupied 8384/22000; that live installation was left running. Discovery/relay/NAT were disabled in disposable tests. [Coexistence report](https://github.com/hfatih/starlit-sync/blob/f03c35bcc36e15c44a6ece2085a2a4377b4dc8e0/docs/coexist-report.json).
- The per-user installer was executed with `-NoShortcut` under temporary LOCALAPPDATA. It copied the exact executable hash into `Programs/Starlit Sync`; all PowerShell scripts parsed without errors. The real Start menu shortcut was inspected in source, not installed into the user's menu by the tests.
- Rapid same-second theme changes now use nanosecond ETag precision; a regression reproduces the previous stale 304 and verifies that unchanged assets still return 304. ETag validation also takes precedence over a stale cached date. Linux CI exposed this race during the alternate-theme check.
- Independent source review led to regression fixes for root containment and atomic directory-only FIFO rejection, relative proxy URLs, stale editor requests, parent precedence, duplicate rules and parsing cost. Modal automation waits for initial includes and Bootstrap lifecycle events rather than relying on sleeps.
- Generated logo source/prompt: [Starlit emblem](../assets/STARLIT-LOGO.md). Screenshots come from disposable test profiles. The application has no new runtime dependency.

No production configuration, sync folder or FiveM resource was changed. Remote browsing means known files inside an already shared folder, not another computer's unshared filesystem. Receive-only does not impose OS file permissions. Native macOS, WAN/NAT behavior and long-running large-tree endurance were not exercised. GitHub Actions separately verifies Linux/Windows builds and the same full UI suite on Linux.
