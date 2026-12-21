# Changelog

## 1.2.0

- Add a compact Intersoft professional training footer and optional WhatsApp enquiry button (+91 9824144698).
- Show a general or SSD/NVMe training hint based on the selected controller family.
- Open a fixed, prefilled enquiry link only after a click; no drive data or automatic telemetry.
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
