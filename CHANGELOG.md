# Changelog

## Unreleased — v1.3.0 (prepared)

- Native drive information and standard ATA/NVMe Identify queries.
- NVMe SMART health, temperature, usage, power cycles and media error information where supported.
- Searchable local NAND reference database, archive-based reference examples and saved observations.
- NAND geometry calculator: channels, CE, dies, planes and estimated raw capacity.
- Improved CH/CE topology detection with reported dimensions, explicit mask inference and bank-order estimates; structured map export.
- Read-only sector viewer with HEX/ASCII display and binary export.
- Bounded read diagnostics for up to four consecutive sectors, latency and error reporting.
- Local diagnostic reports and raw Identify/SMART exports.
- Standard diagnostics can run without Flash ID.zip. All 17 original Flash ID backend profiles remain available.

Offline tests and Windows x64 compilation passed. Release publication and hardware validation pending.

## 1.2.0

- Preserve the existing Flash ID and CH/CE Map workflows.

## 1.1.0

- Dedicated CH / CE Map button with fixed-width channel columns and CE rows.
- Distinguish direct IDs, explicit zero/FF, conflicting IDs, and unreported slots.
- Infer a candidate layout only from complete uniform contiguous banks plus consistent CH/CE masks; no guessed bank ordering.
- Save Flash-map.txt with session context.
- Add regression tests; no new vendor commands.

## 1.0.0 — 2026-12-21

Initial public-ready release of the original Go wrapper.

- Native Windows drive selection, controller hints and explicit mode selection.
- Catalogue of 17 executable profiles across 14 packages.
- SHA-256-checked on-demand extraction from a locally supplied archive.
- NAND report parsing, raw logs, disk protection and pre-run identity checks.
- Source-only MIT repository, third-party notices, CI and portable wrapper release.

Known limitations: no native reimplementation of vendor commands, no automatic probing, no confirmed live Windows or physical device tests, no third-party backend redistribution, and no universal ROM/USB support.
