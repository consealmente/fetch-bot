# Vital Tournament Explorer 3.2.0

Electron desktop application with GitHub-connected update checks. The public stable update feed is https://github.com/consealmente/fetch-bot/blob/main/updates/latest.json. The installed Windows app checks on launch and via Check for updates. It downloads app files only, checks their SHA-256 hashes, stages the bundle, preserves a backup of the previous app, and asks before restarting. Trust the repository owner: checksums detect corruption, not malicious changes by someone with repository access.

Run `npm install` and `npm start` for development; `npm test` runs offline tests. To publish a version, bump `package.json`, run `npm test`, then `node publish.cjs "Release notes"`. Commit the generated `updates/latest.json` to the main branch only when ready. This file includes every runtime source file, allowing users to skip intervening versions. The current Electron runtime remains unchanged by these app-only updates.
