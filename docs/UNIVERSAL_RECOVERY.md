# Universal workspace backup and recovery

The universal workspace is separate from the existing CMMC Level 1/2 workspace. Back up both when both are in use. Archives contain plaintext metadata and evidence; use only approved encrypted storage. Integrity checks do not prove source authenticity or compliance.

## Browser

- Open Universal workspace and choose **Download universal backup** after confirming approved storage.
- Restore from the universal workspace entry screen only when the universal directory is absent. Existing, incomplete or damaged directories are never overwritten. Preserve them first.
- Browser export allows up to 63 MiB of workspace data. Browser restore accepts up to 12 MiB compressed and 64 MiB expanded. Larger archives require the offline CLI.

## Offline CLI

Stop the app before CLI backup or restore. Use a new restore destination.

```sh
opencmmc cmmc universal-backup --data-dir ./private-assessment --archive ./approved-encrypted-backups/universal.zip
opencmmc cmmc universal-verify-backup --archive ./approved-encrypted-backups/universal.zip
opencmmc cmmc universal-restore-backup --archive ./approved-encrypted-backups/universal.zip --out-dir ./restored-universal
opencmmc cmmc ui --data-dir ./restored-universal
```

The ZIP includes the exact workspace JSON and every registered evidence file, including evidence not linked to a review. The separate manifest schema binds member names, lengths and SHA-256 digests. Restoring verifies both the manifest and the workspace's recorded evidence hashes. Unsafe paths, unexpected entries, duplicate members, symlinks, oversize data, missing evidence and changed hashes are rejected. A manifest is not a digital signature.

No source directory is deleted. Do not remove an incomplete or damaged workspace simply to make restore possible. Preserve it in approved storage and use a fresh parent directory instead. Test recovery on synthetic data before relying on this mechanism.

This feature is in source pending release qualification.
