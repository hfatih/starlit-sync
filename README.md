# Starlit Sync

**English** · [Türkçe](README.tr.md)

A [Syncthing](https://github.com/syncthing/syncthing) fork with the soft pink Starlit theme and simpler synchronization settings. Your files move directly between your devices; no cloud account is required.

Based on **Syncthing v2.1.7**. Starlit Sync and standard Syncthing can connect to each other.

![Starlit Sync workspace](docs/screenshots/starlit-sync.png)

## What changed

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

Download the Windows artifact from the latest successful [Starlit Sync build](https://github.com/hfatih/starlit-sync/actions/workflows/starlit-sync.yml), extract the whole package, and run **starlit-sync.exe**. The browser opens automatically. You can also run `Start-StarlitSync.ps1`, which explicitly selects Starlit's own configuration directory.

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

## Configuration and existing installations

| Platform | Default configuration and data directory |
| --- | --- |
| Windows | `%LOCALAPPDATA%/StarlitSync` |
| macOS | `~/Library/Application Support/StarlitSync` |
| Linux | `$XDG_STATE_HOME/starlit-sync` or `~/.local/state/starlit-sync` |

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
go run build.go -no-upgrade -version v2.1.7-starlit.2 build syncthing
./starlit-sync serve
```

The upstream build target remains named `syncthing`; the output is `starlit-sync` or `starlit-sync.exe`. Builds default to `noupgrade`, so Syncthing's binary updater cannot replace this fork. Update by building or installing a new Starlit package.

## Verification and development

```sh
node --test script/starlit-controls.test.cjs
go generate ./lib/api/auto
go test -parallel 1 ./lib/config ./lib/locations ./lib/api ./lib/assets ./lib/build
```

GitHub Actions runs these checks, builds Linux/Windows artifacts, and runs the complete 41-check embedded UI suite on Linux. Nineteen dialogs and all main form tabs are checked across desktop/mobile sizes, including keyboard operation, persistent dialog actions, theme changes and authentication. [Verification notes](docs/VERIFICATION.md) describe real headless-browser tests and interoperability checks against the official Syncthing executable.

Optional integration scripts:

- `script/starlit-ui-check.cjs`: set `PLAYWRIGHT_MODULE` to an installed Playwright package and `CHROME_PATH` if Chrome is in a different location.
- `script/starlit-peer-check.cjs`: set `SYNCTHING_PEER_BINARY` to a verified official Syncthing executable.

Both create temporary profiles, use loopback-only networking, and write local reports to `qa-artifacts/`. They do not use production configuration.

The product branch is **starlit**; **main** retains upstream history. Merge new stable Syncthing versions into `starlit` and run the checks before packaging.

## License and attribution

This fork and Syncthing are licensed under **Mozilla Public License 2.0**. Original [LICENSE](LICENSE), [AUTHORS](AUTHORS) and source notices are preserved. Starlit Sync is an independent project, not an official Syncthing product. Protocol identifiers and Go module paths are retained for upstream compatibility.

[Original README](README.upstream.md) · [Syncthing documentation](https://docs.syncthing.net/) · [Report an issue](https://github.com/hfatih/starlit-sync/issues)
