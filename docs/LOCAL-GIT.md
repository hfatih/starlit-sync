# Local Git reviews in Starlit Sync

[Türkçe kullanım](LOCAL-GIT.tr.md)

## Complete releases

**Never serve files directly from the inbox.** Normal sync delivers individual files. This optional mode requires Starlit .13 or newer on both ends and a separate server launcher. It selects a version for the next start and leaves running processes alone.

1. Start with a dedicated empty Send Only share. Publish the entire initial set through one or more approved local reviews. Future reviews can change a single line. Keep unreviewed files out of this share.
2. On the receiver use a dedicated Receive Only inbox accepting deletions from just one trusted sender. In **Local Git**, leave both top selectors empty. Open **Receive complete releases**, check the sender ID, type the inbox ID and enable the receiver. One inbox per profile is supported.
3. On the latest published review, confirm the staging folder ID and choose **Send complete release manifest**. This explicit step matches the full published Git tree and writes reserved file `starlit-release.v1.json`. For rollback publish a reviewed revert and send a new manifest.
4. Refresh the receiver. It checks the connected sender’s index and requests missing files in batches of up to 256 every 15 seconds. It does not force replacement of local edits. If verification fails, the previous selection remains. Confirm the selected Git ID on all required receivers before staging the next update.
5. Use the **ReleaseRoot** shown on the receiver and a trusted, separately installed server executable. Example paths below.

```powershell
.\Start-StarlitRelease.ps1 -ReleaseRoot 'D:\Starlit\starlit-live\<key>' -Executable 'D:\Server\FXServer.exe' -ServerArguments @('+exec','server.cfg')
```

Starlit verifies the file set, lengths and SHA-256 in the private `starlit-live/<key>/v-<digest>/files` tree before replacing `current.json` atomically. The launcher rechecks everything before starting in that directory and stops if no complete version exists. Keep logs, caches and databases outside the tree. Monitor disk space as old versions are retained. Requires hard links. Limits are 100,000 files, 64 MiB per file, 16 GiB total and a 32 MiB manifest. Byte verification cannot validate game configuration or guarantee simultaneous activation across machines.

**Preview selected changes** shows the resulting file's size, SHA-256 and available diff. The full comparison still shows the entire source file. Selecting all removals from a file absent on test deletes the release copy and requires deletion approval. Open a fresh comparison after an upgrade. Line selections belong to a specific path, input pair and, for restores, backup commit. Existing PRs keep their saved contents.

When a moved setting such as `set locale` or `sv_maxclients` would appear more often than in either file, select its removal and addition together. Commands that affect different principals or resources may appear on separate rows. Review the result because the picker does not interpret the server configuration. Text containing lone carriage returns only supports whole-file selection.

Creating a missing file uses a hard link to the complete temporary file to avoid overwriting a concurrent creation. If the filesystem or permissions prevent hard links, Starlit stops the creation or deletion. This also applies to recovery. Keep other writers out of the destination during a release. Existing file replacement and removal still involve a short interval between the final check and the filesystem operation.

In a changed `.cfg` block, Starlit matches settings by key. Unmatched, repeated or reordered rows may appear as separate removals and additions. To rename a setting, select both the removal and the addition. Filtering preserves your selections. Use **Show all selections** to review hidden files. Opening a PR displays its complete file list.

Only one publish, interrupted release recovery or restore to test can run at a time. Compare again if folder settings change.

Before recovery, keep the release folder paused and check that the original recipients are still configured. Starlit checks the Git branch and every affected file before starting recovery. An unexpected change stops recovery. A successful restore to test requests a Syncthing scan of that path. If the scan fails after the write, rescan the test folder instead of repeating the restore.

If the folder editor reports conflicting ignore rules, copy your edits before reopening the folder. Merge them with the latest rules. If exclusions change while a backup is being prepared, save a fresh backup after checking the rules.

## Automatic backups without a pull request

Starlit checks the Git object size before loading it and verifies the current file's backup before replacement. Once the file has been written, Starlit allows up to 90 seconds for the new backup and verification even if the browser disconnects. If the result is uncertain, check the test file and refresh history before repeating the operation.

For an enabled backup, retry delays start at five seconds and double up to one minute. A retry checks the entire folder, even without a new edit. Refresh the backup panel to see the last successful check and scheduled retry. Intermediate versions overwritten during an outage cannot be recovered. Resuming a folder or detecting a gap in the event stream also schedules a full check.

Starlit checks recovery journals before starting synchronization. A recognized interrupted release keeps its destination paused until recovery completes. Older journals may need access to both original paths. Keep the review board and Git archive together. Never remove a pending journal to resume a folder. This safeguard cannot control other programs sharing the same directory.

1. Ensure Git is on the review machine's PATH. On Windows, make sure `K:\FivemYedek` exists and is writable. There is no drive fallback.
2. Choose a two-way or receive-only test folder in **Local Git**. Open **Git backups → Enable and save first backup**. No release folder or PR is required. Enable each folder separately.
3. The engine groups Syncthing index notifications every two seconds and rescans on startup and every five minutes. Keep Starlit running. The browser can be closed. Rapid edits may share one snapshot. Use **Back up now** before important changes. Identical contents do not add a revision. Refresh to load recent versions.
4. Choose a timestamp and search for a file. **File history** lists that file's versions. For a deleted file, browse an earlier snapshot. **Older versions** pages back 50 entries at a time.
5. Compare the current test copy with the saved version. Select and preview the desired rows or check **Restore the whole file**. Enter the test folder ID to confirm. Starlit saves and verifies the current file before replacement, rejects stale previews and records the restored version.

[Example restore screen](screenshots/git-backups.png)

Restores write only to test. Two-way shares send the restored content to their peers. Receive-only changes stay local. Keep production devices off the test share. Publishing still requires the separate review workflow.

Windows keeps the bare Git repository at `K:\FivemYedek\StarlitSync\<key>\history.git`. Other platforms use `StarlitSync/<key>/history.git` under the Starlit data directory. Check **Backup location** for the path. The key includes the profile, folder ID and resolved path. Changes to those values select a different archive. Before overwriting an existing file under `C:\FivemRP` on Windows, the restore operation also verifies a separate timestamped copy under `K:\FivemYedek`.

Keep backups private and outside synchronized folders. Secrets can remain in Git. Stopping automatic backups preserves existing versions. Monitor free space as history is retained indefinitely. A repository cannot protect against loss of its own disk. Each snapshot supports up to 100,000 regular files of up to 64 MiB each. Ignored paths, Git metadata, links, oversized files, Syncthing temporary and internal files and empty directories are excluded. Only file contents are versioned. See the line selection limits below.

## Set up two independent shares for publication

Install Git on the review machine and ensure `git --version` works on the PATH used by Starlit. No account or Git remote is needed. The receiving machine can run standard Syncthing.

- Share the test folder with the test server. Keep the live server off that share.
- Start the release folder with a verified copy of the current live files. Use a separate **Send Only** share on the review machine and **Receive Only** on the intended live device. Test in a disposable directory before using a production path. Keep an independent backup. Avoid overriding the remote state with an empty directory.
- Keep the two folder roots and Starlit's data directory separate. Protect access to the Starlit GUI and API. Direct writes to the release folder still sync normally and bypass the review workflow.

## Check delivery

Open a published review and choose **Check delivery**. A local save can finish while the receiving device is offline. Avoid repeating the publication. After reconnecting, wait for the scans and request a new check.

Starlit checks the current release files against the published bytes and the local Syncthing index. Each connected recipient must report the same version and blocks, including a matching tombstone for a deletion. Expand unconfirmed paths to see what remains. An offline or paused peer or an index still catching up cannot confirm delivery. If a later release changed a path, check the latest review.

Results describe the last reported indexes at the time shown. They cannot attest to remote disk contents or activation by the server application. Multi-file updates can arrive one file at a time. Wait for every required recipient before activating a dependent set.

Updated Starlit receivers recheck outstanding pulls after reconnecting, reuse verified blocks at matching offsets and rehash resumed files before replacement. Single-block files or missing, expired or incompatible partial files may require a fresh download. The existing temporary retention setting (`keepTemporariesH`, default 24 hours) is unchanged. Standard Syncthing receivers use their own transfer behavior. Receive-encrypted folders retain their protocol limitations.

## Sync conflicts and interrupted releases

- If a file such as `server.cfg` has a sibling named `server.sync-conflict-….cfg`, preserve both versions and reconcile them before retrying. Conflict copies remain viewable and eligible for automatic backup under the usual exclusions and size limits. Starlit does not delete them. Normal reviews check both folders, reverts check the release folder, and restores check the test folder. Unrelated files do not block the operation.
- The final Git restore write and rehash run on Syncthing's folder worker, serialized with pulls and scans. The worker rechecks readiness before writing. Resuming after a release or recovery queues the affected paths for rehashing. Check delivery separately on receiving devices.
- Git writes, ignore edits, native version restores, override, revert and database reset share a local API lock. A concurrent operation, even in another folder, may receive HTTP 409. Refresh before retrying. If a connection failed after submission, check the actual files before repeating any write.
- After pausing the destination, a local publication has its own five-minute deadline. Recovery has a separate five-minute deadline. If the browser loses the response, it retries status reads only. Refresh the board before continuing. Check remote delivery separately.
- New journals use a small `release-progress` file alongside `reviews.json` and `archive.git`. Keep all three together. Starlit records intent and completion for each file. Rollback walks the changes in reverse, narrowing the remaining range. Missing or inconsistent progress blocks recovery.
- Inspect the path shown for an interrupted file operation before explicitly authorizing its rollback. A third-party write with identical bytes cannot be distinguished. Unexpected contents stop recovery. Older journals may have no recorded count. Inspect all files in that case.
- A new pending release can be recovered with the test volume offline if the original folder IDs and destination match a unique hold and the local Git archive and release directory are available. Before clearing the journal Starlit marks existing indexed files for a rescan. Durability depends on the filesystem and storage hardware.
- New journals record the resolved release path. At startup, Starlit also pauses shares of a parent or child directory of that path. Resolve the overlap before recovering. Review any other paused shares separately afterward. The lock only covers this Starlit instance.

## Review and publish

Approval checks the stored Git contents, files, exclusions, release branch and recipients. A regular PR checks the complete test source. A revert uses the published contents. Publication repeats the checks. After a comment, approval change, close or reopen in another tab, review the refreshed entry before acting again.

**Revert a faulty release** by opening its published PR. An existing open or published revert is linked directly. Check the inverse diff and deletion count, approve, then choose **Publish revert**. The original recipients must match. A later release touching any of the same paths blocks the revert even if the bytes match again. Undo faulty releases newest first using their own revert requests. To retain newer edits to the same file, prepare a correction on test and submit the desired lines in a new PR. Unrelated releases remain intact.

New releases remember local permission bits for deleted files. Recreating a file deleted by an older release requests owner-only read and write permissions when no mode was recorded. Ownership and ACLs are outside the snapshot.

**Local API change** · Refresh open browser tabs after upgrading. Clients of `/rest/starlit/review` must send the displayed item's `history.length` as `revision` and its `commit` for item previews, comments, approval, withdrawal, close, reopen, publish and rollback. Issue commits are empty. Recovery uses the pending item's revision and `pending.next` as the commit. Refresh the list on conflict and inspect the current entry before acting.

1. Choose **Local Git**, select the folders and compare. Optionally scope the scan to a subfolder. Click a **filename** to choose individual changes. The checkbox next to the filename selects the entire file.
2. If five adjacent settings changed in `server.cfg`, tick just the row from `port 3010` to `port 3020`. Check that the counter shows **1 / 5** and use **Preview selected changes**. Add a title, test notes and an optional issue link. Open a pull request. Git stores the release file before and after applying only the selected lines, including any secrets in those versions.
3. Leave the request open, comment, close, reopen or approve it. Reselect the same folder pair to revisit reviews. Approval is a manual test attestation by someone with GUI access. The workflow does not implement separate reviewer accounts or verify that a game server ran the files.
4. Verify the devices, confirm deletions separately and type the destination folder ID to publish. Starlit rechecks both copies, pauses the release share, writes and verifies each change, then resumes Syncthing. A different recipient set or changed file blocks publication.
5. Compare again to see the four remaining changes. The test file stays intact. A published request confirms a **local** update. Check the connected devices for delivery. Syncthing transfers the resulting files individually. The workflow does not restart a service or switch an entire remote directory atomically.
6. To undo a published request, open a revert request and review it the same way. The previous contents come from Git. Local test files stay untouched. A newer change to an affected release file blocks the revert.

An interrupted write leaves a recovery journal. Keep the release share paused, open the same pair and refresh to restore the previous contents. A conflicting outside edit is never intentionally overwritten. Resolve conflicts before resuming. A crash before the first write or after verification can also leave the folder paused with no pending writes. Inspect the folder before resuming manually.

## Storage and limits

Select additions, deletions or replacements in UTF-8 text up to 512 KiB per side and 10,000 changed rows. The old and new values of a replacement share one checkbox. Larger, binary or non-UTF-8 files and BOM-only or LF/CRLF-only changes require whole-file selection. Check the preview for moved lines or interdependent settings. Starlit compares text and does not validate configuration syntax. Even a change in an unselected line of a reviewed file blocks publication until a fresh review.

Starlit creates a bare Git repository and an adjacent `reviews.json` per ordered pair of folder IDs and canonical paths under `starlit-reviews` in the local data directory. Keep both files and the full repository private and outside synchronized directories. The archive covers reviewed files only. Review branches capture before and after content, and the `live` branch records completed releases. Server state is compared against the local send-only copy. Changes made only on the receiver are outside this comparison.

Both trees together are limited to 200,000 entries and 16 GiB of file reads per comparison. Each review accepts up to 256 paths and 64 MiB across both versions. Diffs cover UTF-8 text up to 512 KiB per side. Other files show byte counts and SHA-256. Renames are a deletion and an addition. The comparison skips Git metadata, Syncthing internal and temporary files, and paths excluded on either side, including excluded parent directories. Directory links and special files are unsupported. Empty directories, permission-only edits, ownership, ACLs and extended attributes are outside the content history.

## Design references

| Reference | Local application |
| --- | --- |
| [Gitea pull requests](https://docs.gitea.com/usage/pull-request) | A proposal has its own diff, comments, issue link and approval. Starlit stores these on the review device. |
| [GitLab deployment safety](https://docs.gitlab.com/ci/environments/deployment_safety/) | Prevent concurrent releases and reject outdated file contents before writing. |
| [Argo CD selective sync](https://argo-cd.readthedocs.io/en/stable/user-guide/selective_sync/) | Apply an explicit subset of changes. Starlit lets reviewers choose entire files or individual text edits. |
| [Syncthing folder types](https://docs.syncthing.net/users/foldertypes.html) and [ignore rules](https://docs.syncthing.net/users/ignoring.html) | Separate test and release shares. Keep the release share send-only and respect exclusions from both sides. |
| [Syncthing versioning](https://docs.syncthing.net/users/versioning.html) | Optionally retain files replaced by remote changes on the receiver. The Git history on the sender provides the content for a reviewed revert. |
| [Git reference updates](https://git-scm.com/docs/git-update-ref) and [diff](https://git-scm.com/docs/git-diff) | Check the expected previous release ref and render a local unified diff without external diff tools. |
