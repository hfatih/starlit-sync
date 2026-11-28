# Starlit Sync

Fatih requested a real Syncthing fork named starlit-sync, the shared soft pink Starlit theme, and simpler synchronization settings. He delegated implementation with “hadi başla”.

## Approach
Extend Syncthing v2.1.7's existing embedded AngularJS/Bootstrap GUI. A separate desktop wrapper duplicates configuration and increases memory use; rewriting the engine increases risk without serving the request. Keep upstream Go module paths and protocol compatibility, MPL-2.0 notices, authentication, sharing approval, encrypted folder restrictions, and the full settings editor.

Use AI Usage Hub's inspected theme tokens: #09090b background, #151519 surfaces, #f0abc5 accent. Add an independently selectable Starlit theme, used by new profiles. Existing theme preferences remain intact. Use a small original SVG mark and wordmark; retain upstream credit in About and README.

## Behavior
- First settings tab: device name, clearly described bandwidth presets and exact KiB/s inputs, LAN limit toggle. Apply only the two bandwidth fields; custom values stay custom. Save/Cancel use the existing settings workflow and validation.
- Folder General tab: native radio choices for bidirectional, send only, receive only with concrete consequences and deletion warning. Reuse currentFolder and setDefaultsForFolderType; encrypted folders remain under the original restricted editor.
- Dashboard: direct Add Folder, Add Device, Settings, Show ID actions; a concise first-use guide, real existing state only.
- Build a starlit-sync executable using upstream build machinery with noupgrade. Updates must never replace the fork with upstream Syncthing. Default fresh launches use a separate Starlit config directory and port; importing production config is an explicit user action.
- No running production sync, no changes under C:/FivemRP, no desktop control.

## Verification
Node built-in tests for preset boundaries and preservation; real headless browser interaction against an isolated instance, including save/cancel, custom limits, folder type persistence, keyboard/mobile layout and theme loading. Go config/API tests plus a Windows build. CI covers Node, affected Go packages, and Linux/Windows builds. Build artifacts remain uncommitted. Keep upstream main and make starlit the default branch of the fork.

## Interface refinement

The user requested a more polished interface and English/Turkish READMEs after the first implementation. The revision replaces the legacy equal-column dashboard with a coherent folder/device workspace, a real transfer strip, visible folder paths and directions, focused empty states, collapsed local technical details and mobile tabs. README.md is English; README.tr.md matches its content in Turkish. No engine or synchronization behavior changes in this revision.
