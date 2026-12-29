# Starlit Sync

**English** · [Türkçe](README.tr.md)

A [Syncthing](https://github.com/syncthing/syncthing) fork with the soft pink Starlit theme and simpler synchronization settings. Your files move directly between your devices; no cloud account is required.

Based on [Syncthing v2.2.0](https://github.com/syncthing/syncthing/releases/tag/v2.2.0). Starlit Sync and standard Syncthing can connect to each other.

**[v2.2.0-starlit.13 · Download for Windows](https://github.com/hfatih/starlit-sync/releases/tag/v2.2.0-starlit.13)** · Optional complete releases. Keep the server separate from the receive folder. Starlit retries missing files and selects a version for the next launch only after verifying its entire file list. [Set up both devices](docs/LOCAL-GIT.md#complete-releases) · [Verification scope](docs/VERIFICATION.md)

**v2.2.0-starlit.12 · Transfer recovery and receipt checks** reuses verified ranges in partial downloads and adds an on-demand comparison with each recipient’s announced file versions. [Delivery guide](docs/LOCAL-GIT.md#check-delivery) · [Verification scope](docs/VERIFICATION.md)

**v2.2.0-starlit.11 · Interrupted releases** tracks each file during publishing and rollback. After a lost response the UI checks local status without repeating the write. [Recovery guide](docs/LOCAL-GIT.md#sync-conflicts-and-interrupted-releases) · [Verification scope](docs/VERIFICATION.md)

**v2.2.0-starlit.10 · Sync conflicts and recovery** coordinates Git restores with the Syncthing folder worker, checks selected files for conflict copies and protects interrupted releases across overlapping shares. [Recovery guide](docs/LOCAL-GIT.md) · [Verification scope](docs/VERIFICATION.md)

**v2.2.0-starlit.9 · Approvals, releases and reverts** checks file contents and recipients before approval, rejects stale decisions and protects later releases when reverting. [Local Git and API changes](docs/LOCAL-GIT.md) · [Verification scope](docs/VERIFICATION.md)

**v2.2.0-starlit.8 · Line selection and Git restore** ties each selection to the compared files, previews the resulting size and SHA-256, and checks the backup before and after a restore. [Usage and limits](docs/LOCAL-GIT.md) · [Verification scope](docs/VERIFICATION.md)

**v2.2.0-starlit.7 · Backup retries and interrupted releases** retries failed backups and checks for missed events. When Starlit identifies an interrupted release, it keeps the destination paused until recovery, including after restart. [Verification scope](docs/VERIFICATION.md)

**v2.2.0-starlit.6 · Git and sync fixes** batches reads of reviewed files, checks the whole release before recovery and asks Syncthing to scan a restored path. The folder editor detects conflicting edits to ignore rules. [Verification scope](docs/VERIFICATION.md)

**v2.2.0-starlit.5 · Backup and review fixes** narrows Git lookups for small edits and collects changes during long backups. The review screen lists every PR file and flags hidden selections. The line picker matches `.cfg` settings by key. [Build and verification scope](docs/VERIFICATION.md)

**v2.2.0-starlit.4 · Automatic Git backups** record test folder edits without a pull request. Choose **Local Git → Test folder → Git backups → Enable and save first backup**. Restore a file or selected lines to test. Windows requires access to `K:\FivemYedek`. [Backup scope and recovery](docs/LOCAL-GIT.md) · [Restore screen](docs/screenshots/git-backups.png)

**v2.2.0-starlit.3 · Line selection** lets you publish one of five changes in `server.cfg`. Click the filename, tick the desired row and preview the result. The other four edits stay in test.

**v2.2.0-starlit.2 · Local Git** compares a test folder with a separate send-only release folder. Link issues, approve a local pull request and publish or revert it later. Review history stays on this computer. The review machine needs Git on PATH. The receiver only needs Syncthing.

[Setup, workflow and recovery](docs/LOCAL-GIT.md) · [Example screen](docs/screenshots/local-git.png)

**v2.2.0-starlit.1** includes four subsequent upstream fixes for Turkish filenames, relative paths, internal files and Windows ownership. The file picker skips sync metadata and temporary files. If saving exclusions fails, the editor keeps your selection and waits for a retry before saving the folder settings. Older versioning settings can be edited even when the retention period is missing.

![Starlit Sync workspace](docs/screenshots/starlit-sync.png)

## What changed

- A sculpted rose star logo, matching app icon, fine line icons and a quiet starlight background in the AI Usage Hub family.
- A **Files** browser with nested local/shared views and checkbox exclusions.
- One consistent soft pink interface across the workspace, device and folder dialogs, settings, logs, alerts, version history and login. Desktop navigation keeps common actions within reach; compact screens keep the original top menu.
- **Easy settings** for device name, speed presets, custom limits and local network limits.
- Plain descriptions for **two-way**, **send-only** and **receive-only** folders, alongside change detection and file versioning.
- The complete Syncthing sharing, encryption, authentication and advanced configuration tools remain available.
- Turkish translations for the new interface. Other Syncthing languages remain available, with English fallback for new strings.
- A separate Starlit configuration directory and disabled upstream binary upgrades.

![Easy settings](docs/screenshots/easy-settings.png)

<details>
<summary>Folder, device and advanced settings</summary>

![Folder settings](docs/screenshots/folder-settings.png)
![Device settings](docs/screenshots/device-settings.png)
![Advanced settings](docs/screenshots/advanced-settings.png)

</details>

## Get started on Windows

Download the Windows ZIP from [Releases](https://github.com/hfatih/starlit-sync/releases/latest), extract the whole package, and run **starlit-sync.exe**. The browser opens automatically. You can also run `Start-StarlitSync.ps1`, which explicitly selects Starlit's own configuration directory.

For a separate per-user Windows installation, double-click **Install-StarlitSync.cmd** (or run `Install-StarlitSync.ps1`). It copies the app to `%LOCALAPPDATA%/Programs/Starlit Sync` and adds a distinct **Starlit Sync** Start menu shortcut. It does not start automatically, install a service or change a Syncthing installation. The portable executable remains available.

The default interface address is **http://127.0.0.1:8385**. On first launch, a free port is selected if the default is occupied; the actual address is printed in the log.

1. Run Starlit Sync or standard Syncthing on the other device.
2. Use **Add Remote Device** to add its device ID. Accept the connection on the other device.
3. Add a folder, choose how it should sync, and select the device in **Sharing**.
4. Accept the folder on the other device and choose its local destination.

Both devices need to be running and connected for files to transfer. Local/global discovery, NAT traversal and relay support are inherited from Syncthing.

## Understand your settings

| Folder mode | This device sends local changes | This device applies remote changes |
| --- | --- | --- |
| Two-way | Yes | Yes |
| Send-only | Yes | No |
| Receive-only | No | Yes |

Deletions can synchronize too. Receive-only is not a backup. File versioning retains files replaced or deleted by **remote** changes; it does not back up local edits.

**Easy settings** offers three speed profiles. Unlimited uses `0 / 0`, Balanced uses `2048 / 512 KiB/s`, and Low bandwidth uses `512 / 128 KiB/s` for download/upload. Selecting a profile changes only those two limits. You can enter custom whole-number limits; `0` means unlimited and `1024 KiB/s = 1 MiB/s`. These are speed limits, not data quotas. Local transfers are limited only when the LAN option is enabled. Changes apply after **Save**; closing the dialog lets you discard them.

Use **File Versioning** for retention settings and **Advanced** for scan timing and the remaining options. The theme can be changed under **Settings → GUI**.

## Choose files and subfolders

Open a folder's **Files** button (or **Edit → Files**). **On this device** lists files inside that configured folder, including excluded items so they can be selected again. Open subfolders by name and use the breadcrumbs to go back. Mark **Exclude** for an individual file or a whole folder. A parent selection covers everything below it. **Save** applies the selections; **Close/Cancel** discards them. No files are deleted by this selection step.

**Shared file index** shows known files in this shared folder, including entries announced by connected peers. It is not a live browser of another computer's unshared disks and does not download or preview contents. Refresh after a scan if needed. Both views show up to 1,000 items at a time; use advanced patterns for larger directories or unusual names.

Existing **Ignore Patterns** remain in order. Visual selections use exact paths in a marked block; removing a selection restores any underlying advanced rule. For example, an existing `*.tmp` rule still excludes temporary files after a visual selection is cleared. Exclusions are local to this device. If you manually edit the generated block into wildcard rules, use **Ignore Patterns** to maintain it.

**Receive-only** controls synchronization direction; it does not make files read-only in Windows/macOS/Linux. Local edits stay local. Use file permissions for an operating-system read-only policy.

![Selective synchronization](docs/screenshots/files.png)

## Configuration and existing installations

| Platform | Default configuration and data directory |
| --- | --- |
| Windows | `%LOCALAPPDATA%/StarlitSync` |
| macOS | `~/Library/Application Support/StarlitSync` |
| Linux | `$XDG_STATE_HOME/starlit-sync` or `~/.local/state/starlit-sync` |

Fresh Starlit profiles use separate network defaults:

| Purpose | Syncthing | Starlit Sync |
| --- | --- | --- |
| Web interface | 8384 | 8385 |
| TCP/QUIC transfer | 22000 | 22001 |
| LAN discovery | 21027 | 21028 |

Starlit has its own IPv6 discovery group too. Starlit peers discover each other locally. To connect to stock Syncthing, use global discovery or set its address explicitly, for example `tcp://192.168.1.20:22000`; a Starlit peer normally uses `:22001`. Existing profiles keep explicit discovery/listen settings. If upgrading an older Starlit profile, adjust those under Advanced if they overlap your Syncthing ports. A fresh install does not adopt an old profile.

Starlit creates its own device identity, keys and database. Existing Syncthing configuration is **not imported automatically**. Explicit `--home`, `--config`, `--data` and their environment overrides still work. The PowerShell launcher explicitly sets Starlit's own `--home`.

Back up configuration before an intentional migration. Never run two processes using the same device identity and database at the same time.

## Build from source

Requires **Go 1.26.2+**. The interface is embedded; there is no npm install or frontend build step.

On Windows, install the upstream Windows resource tool once so the executable includes the Starlit product name and icon. Ensure the Go bin directory is on `PATH`:

```powershell
go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.5.0
./Build-StarlitSync.ps1
./Start-StarlitSync.ps1
```

On Linux/macOS:

```sh
go run build.go -no-upgrade -version v2.2.0-starlit.13 build syncthing
./starlit-sync serve
```

The upstream build target remains named `syncthing`; the output is `starlit-sync` or `starlit-sync.exe`. Builds default to `noupgrade`, so Syncthing's binary updater cannot replace this fork. Update by building or installing a new Starlit package.

## Verification and development

```sh
node --test script/starlit-controls.test.cjs script/starlit-files.test.cjs
go test build.go build_starlit_test.go
go test ./lib/starlitgit
go generate ./lib/api/auto
go test -parallel 1 ./lib/config ./lib/locations ./lib/api ./lib/assets ./lib/build
go test -parallel 1 -run '^(TestIgnores|TestEmptyIgnores|TestUnicodeLowercaseNormalized|TestIsInternal|TestRelUnrootedCheckedWindows|TestUnrootedCheckedSibling|TestLchown)$' ./lib/model ./lib/fs
```

GitHub Actions runs these checks, builds Linux/Windows artifacts, and runs the complete 54-check embedded UI suite on Linux. Nineteen dialogs and all main form tabs are checked across desktop/mobile sizes, including keyboard operation, persistent dialog actions, theme changes and authentication. [Verification notes](docs/VERIFICATION.md) describe real headless-browser tests and interoperability checks against the official Syncthing executable.

Optional integration scripts:

- `script/starlit-ui-check.cjs`: set `PLAYWRIGHT_MODULE` to an installed Playwright package and `CHROME_PATH` if Chrome is in a different location.
- `script/starlit-peer-check.cjs`: set `SYNCTHING_PEER_BINARY` to a verified official Syncthing executable.

- `script/starlit-coexist-check.cjs`: checks separate default settings and simultaneous stock/fork listeners. Uses the same verified official executable.

All three create temporary profiles, use loopback-only networking, and write local reports to `qa-artifacts/`. They do not use production configuration.

The product branch is **starlit**; **main** retains upstream history. Merge new stable Syncthing versions into `starlit` and run the checks before packaging.

## License and attribution

This fork and Syncthing are licensed under **Mozilla Public License 2.0**. Original [LICENSE](LICENSE), [AUTHORS](AUTHORS) and source notices are preserved. Starlit Sync is an independent project, not an official Syncthing product. Protocol identifiers and Go module paths are retained for upstream compatibility.

[Original README](README.upstream.md) · [Syncthing documentation](https://docs.syncthing.net/) · [Report an issue](https://github.com/hfatih/starlit-sync/issues)
