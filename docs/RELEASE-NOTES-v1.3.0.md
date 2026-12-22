# Intersoft Universal SSD & NVMe Flash ID v1.3.0

Expanded diagnostic tools for SSD and NVMe recovery professionals.

## New features
- Native drive information and standard ATA/NVMe Identify queries.
- NVMe SMART health, temperature, usage, power cycles and media error information where supported.
- Searchable local NAND reference database, archive-based reference examples and saved observations.
- NAND geometry calculator: channels, CE, dies, planes and estimated raw capacity.
- Improved CH/CE topology detection with reported dimensions, explicit mask inference and bank-order estimates; structured map export.
- Read-only sector viewer with HEX/ASCII display and binary export.
- Bounded read diagnostics for up to four consecutive sectors, latency and error reporting.
- Local diagnostic reports and raw Identify/SMART exports.
- Standard diagnostics can run without Flash ID.zip. All 17 original Flash ID backend profiles remain available.

## Requirements and limitations
Windows 10/11 x64, administrator privileges. A compatible user-supplied original Flash ID.zip is required for controller-specific Flash ID reads. Standard diagnostics depend on the Windows storage driver and transport; USB bridges may block queries. External utilities are not guaranteed read-only. Test on expendable drives first.

Offline regression tests and Windows x64 cross-compilation passed. Live Windows and hardware validation remain pending.

MIT license applies to the original wrapper only.
