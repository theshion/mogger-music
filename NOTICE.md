# Notice

Mogger Music is a modified version of **TgMusicBot**
(https://github.com/AshokShau/TgMusicBot), Copyright (c) 2025-2026 Ashok Shau,
licensed under the GNU General Public License v3. Mogger Music is distributed under
the same license (see `LICENSE`). Source: https://github.com/theshion/mogger-music

Based on upstream commit `3da93617f522dbbb05321917a45a7337e7d56781` (imported unmodified
in this repository's first source commit, so every change is visible in the history).

## Changes

- `internal/thumb/` (new): now-playing card and welcome banner renderer.
- `internal/ui/` (new): player captions, queue/stop/status texts, sending the card.
- `internal/utils/buttons.go`: new button design (styles, emoji labels, queue button).
- `internal/bot/*`, `internal/calls/*`: new message texts; player sent as a picture;
  callbacks edit the card caption; queue popup; rune-safe truncation.
- `internal/config/load.go`: new defaults (no third-party support links, own banner and
  source link) and `NOW_PLAYING_CARD`.
- `music.sh`: setup and deployment script for a single VPS.
- Removed Heroku/compose files; the upstream README is not included.

## Fonts

`internal/thumb/fonts/` holds Unbounded, Outfit, Noto Sans Devanagari and Anton (Copyright 2020
The Anton Project Authors), licensed under the SIL Open Font License 1.1 (full text in
`internal/thumb/fonts/OFL.txt`), and Special Elite and Permanent Marker, licensed under the
Apache License 2.0 (`internal/thumb/fonts/Apache-2.0.txt`).

## Private chat pictures

`internal/thumb/dm/` and `internal/thumb/zine/` are original artwork made with `tools/dm-art`. The statues in it are
scans from Three D Scans (https://threedscans.com), which are not copyrighted. The lettering
uses Anton, Rubik Dirt and Rubik Distressed (SIL Open Font License 1.1), and Special Elite
and Permanent Marker (Apache License 2.0).
