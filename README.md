# Vital Tournament Explorer

Windows Electron desktop application for exporting Fortnite leaderboard usernames and Epic IDs using Osirion. No GAPLESS, Edge, Python or local HTTP server.

## Updates

The app checks at startup and via **Check for updates**. The stable update feed is `updates/latest.json` on this repository's main branch. When a newer version is available, select **Install & restart**. Each release contains the full app source, with SHA-256 checksums, so skipped versions are supported. Files are staged and swapped with a backup of the old application. Export unsaved results before restarting. This mechanism updates the application files, not the Electron runtime. Checksums detect corruption, not malicious changes by a trusted repository maintainer; protect write access to this repository.

## Publish a version

1. Change the source files and increase `package.json`'s version (for example, `3.3.0`).
2. Run `npm test` (Node 22+). Commit the changes to main without modifying the update manifest.
3. Run **Actions → Publish stable app update**, enter release notes and dispatch from main. The workflow tests, generates and commits the manifest, then creates a GitHub release. Alternatively, run `node publish.cjs "Release notes"` locally and commit the generated manifest yourself. The version must increase.

The raw manifest, not the GitHub release tag, is the source of truth for in-app updates. Publishing is explicit; ordinary source commits do not reach installed clients.

## Development and initial installation

Run `npm install` then `npm start` to launch the development build. The Windows downloader requires Go 1.21+ to compile. Run `bash build-windows.sh` to build the downloader and one-time v3.2 migration patch (the latter targets existing v3.0/v3.1 installs only). The app is installed in `%LOCALAPPDATA%\VitalTournamentExplorer\electron-3.0.0` for compatibility with the original downloader. Close the application before running the migration patch. Existing installations must use the patch; the fresh downloader does not overwrite them. The runtime is downloaded from the official Electron release and checked against its published SHA-256. The Windows executables are unsigned. Live Osirion requests and Windows update installation still need end-to-end testing.
