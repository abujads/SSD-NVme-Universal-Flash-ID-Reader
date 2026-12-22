# Intersoft Universal SSD & NVMe Flash ID

![Platform](https://img.shields.io/badge/platform-Windows%20x64-blue) ![License](https://img.shields.io/badge/license-MIT-green) ![Version](https://img.shields.io/badge/version-1.3.0-orange)

A unified Windows desktop front end for identifying NAND flash in SSDs across SATA, NVMe and compatible USB bridges. Built for data recovery technicians, firmware researchers and storage repair labs.

Instead of manually launching separate controller-specific command-line tools, select the physical drive, underlying protocol, controller family and drive mode in one interface. The application invokes the matching **user-supplied** Flash ID utility and consolidates its output into a bank-wise NAND identification report.

> **Early release:** Windows x64 cross-compilation and offline tests passed. Live Windows and physical SSD validation are pending. This is not a native universal vendor-command implementation, and it is not guaranteed read-only.

## Features

- Native Win32 GUI written in Go; no external Go dependencies.
- Physical disk enumeration with boot/system disk protection and pre-run identity checks.
- 17 backend executable profiles across 14 original tool packages.
- SATA, NVMe and compatible USB bridge workflows.
- Manual Normal, ROM and Loader/GDP mode selection, where the backend supports it.
- Controller model hints, explicit backend selection and SHA-256 verification of required utility files.
- NAND ID parsing, controller and firmware information, backend descriptions, and raw session logs.
- Dedicated CH / CE Map view and saved `Flash-map.txt`; direct coordinates, explicit zero/FF, conflicts and unreported positions are distinct. Uniform contiguous banks can be mapped provisionally with complete reported CH/CE masks; other banks remain unmapped.
- Distinguishes plausible backend responses from incomplete reports, mismatched targets and empty IDs.

## Diagnostic workspace (v1.3.0)

Nine sidebar pages: Drive Information, Flash ID Reader, CH/CE Map, NAND Database, SMART/Health, Geometry Calculator, Sector Viewer, Drive Diagnostics and Reports. Existing controller backend profiles, geometry dashboard and optional training footer are retained. 

- Drive information shows Windows enumeration, model-based controller hints, backend bridge details (when available) and possible small-capacity ROM/loader indicators. No automatic vendor probing.
- Native standard ATA Identify and NVMe Identify Controller/Namespace, plus NVMe SMART/health log, when the Windows bus/driver supports the query. Windows reliability counters are queried on request. USB-specific vendor pass-through is not implemented for these new standard diagnostic queries.
- Searchable NAND reference: one documented user report and examples parsed at runtime from the user-supplied archive, plus locally saved observations. Not a comprehensive NAND database; no guaranteed chip marking or firmware matching.
- Manual geometry calculator, prefilled from complete reported geometry where available.
- Read-only single-sector hex/binary viewer, and explicitly confirmed sample of up to four consecutive sectors (no application retries). Stops on errors or a slow completed response; Windows driver timeouts may still be long. System, boot and unverified targets remain blocked.
- Reports: open the current target's local diagnostic folders and export a combined text report. Raw identify/health/sector binaries are saved locally when successful. No background polling, network telemetry or write-sector commands are added.

See [diagnostic workspace guide](docs/DIAGNOSTIC-WORKSPACE.md) for limitations and safe usage.

## NAND topology and geometry

After a Flash ID read, the map opens automatically. Colour-coded channel cards show CE rows with IDs and evidence status, sized to the reported coordinate extent rather than a fixed minimum. Reported geometry and conditional die, plane and raw-capacity estimates are displayed separately from the map. Select a different page for larger maps. For SMI SATA/USB bank-only reports without CH/CE masks, a four-channel bank-order estimate is selected by default. The assumption is explicit, not confirmed hardware wiring. Choose Strict / reported map or change the assumed channel count. Unreported cells stay unknown, not zero. Full Report retains original bank numbering and raw logs. See [Flash Map](docs/FLASH-MAP.md). Physical package count cannot be inferred from bank responses.



## Controller coverage

| Family | SATA | NVMe | ROM notes |
| --- | --- | --- | --- |
| Silicon Motion (SMI) | Yes | Yes | Supported variants only; SATA `u` option |
| Maxio / Maxiotek | Yes | Yes | SATA GDP may be required; NVMe ROM FID unsupported |
| JMicron | Yes | — | Matching GDP may be required |
| Marvell | MV1120 | MV1160 | Not established |
| Realtek | Yes | Yes | Not established |
| Yeestor / SiliconGo | Yes | — | Firmware mode only |
| Phison | Yes | Yes | Selected controllers only; S12 ROM controller ID only |

USB compatibility depends on the underlying controller, bridge and driver. A family listed above does not imply support for every model. The archive also includes legacy Phison PCI IDE and SMI SD/MMC profiles; these are not general NVMe SSD support. See [backend inventory](docs/CONTROLLER-SUPPORT.md) for exact filenames and constraints.

## Download and run

1. Download `Intersoft-Universal-Flash-ID-v1.3.0-Windows-x64.zip` from the repository's Releases page, and extract it.
2. Obtain the compatible original `Flash ID.zip` archive from a source you are authorized to use. **It is not included in this repository or release.** For Flash ID reads, place it unchanged beside `Intersoft-Universal-Flash-ID.exe`. Exact internal file names and SHA-256 hashes must match `engines.json`.
3. Run the EXE and approve the administrator prompt. Scan drives and select the intended physical disk.
4. Select the actual SATA or NVMe protocol (for USB, choose the underlying protocol), known controller and applicable mode.
5. Click **Read Flash ID**, review the warning and inspect the output. Click **CH / CE Map** to switch to the map, then **Full Report** to return. Open the session folder for raw reports.

Alternate archive location (PowerShell):

```powershell
.\Intersoft-Universal-Flash-ID.exe --archive "C:\Lab\Flash ID.zip"
```

Windows 10/11 x64 is the intended platform. Reports are stored under `%LOCALAPPDATA%\Intersoft\FlashID\Sessions` (via Go's user cache directory). A bank/CE record count is not a physical NAND chip count.

## Intersoft professional data recovery training

Interested in practical HDD, SSD and NVMe data recovery, firmware troubleshooting, MRT and PC-3000 training? [Enquire via WhatsApp (+91 9824144698)](https://wa.me/919824144698?text=Hello%20Intersoft%2C%20I%20am%20using%20Universal%20Flash%20ID%20and%20would%20like%20details%20about%20your%20professional%20data%20recovery%20training%20courses.).

The desktop application has a small, optional training footer. Only clicking its WhatsApp button opens a fixed enquiry URL in the default browser; users choose whether to send the message. No drive data, diagnostic reports or controller information is attached. There is no advertising SDK, background promotional network request, registration requirement or change to Flash ID availability.

## Data recovery safety

**Do not assume these operations are read-only.** The external utilities are opaque and can modify device state. In particular, SMI USB documentation warns of a possible temporary sector write, JM GDP workflows can upload a loader/change modes, and some Phison variants can unlock vendor access. ROM mode selection is operator-declared; it does not place the drive in ROM mode or prove that mode is active.

Use spare lab drives first, disconnect unrelated devices where practical, avoid hot-plugging during operations, and do not interrupt a backend mid-command. No automatic unknown-controller probing, firmware repair, reset or driver installation is performed by the wrapper. System-disk protections and identity checks reduce risk but do not guarantee correct target selection. See [the original user guide](docs/ORIGINAL-USER-GUIDE.txt) for detailed constraints.

## Build from source

Requirements: Go 1.23 or later; Windows x64 target; no CGO or external libraries.

```powershell
go test -v ./...
.\scripts\build.ps1
```

The executable is created in `dist/`. To test extraction of every exact backend and dependency using your own archive:

```powershell
$env:FLASH_ID_ARCHIVE = 'C:\Lab\Flash ID.zip'
go test -count=1 -v ./...
```

The archive-dependent extraction test is skipped when the variable is unset. CI does not run external utilities or communicate with physical disks.

## Architecture

```mermaid
flowchart TD
    A[Native Windows GUI] --> B[Physical disk enumeration and identity checks]
    B --> C[Manual protocol and controller selection]
    C --> D[Hash-verified extraction from user archive]
    D --> E[Selected external Flash ID backend]
    E --> F[Raw logs and NAND ID parser]
    F --> G[Unified identification report]
```

- `main_windows.go`: Win32 GUI, enumeration, external backend orchestration.
- `core.go`: catalogue, matching, extraction and report parser.
- `engines.json`: exact backend metadata and file integrity hashes.
- `flashmap.go`: channel/CE map formatter and conservative mask-based inference.
- `flashmap_test.go`: map regression tests.
- `core_test.go`: offline tests; no live device commands.

## Contributing

Contributions are welcome from storage firmware engineers, data recovery technicians, Go developers and SSD hardware researchers. Help is especially valuable for verified controller compatibility, USB/SAT and NVMe bridge behavior, sanitized report samples, safe parser improvements and documentation. Read [CONTRIBUTING.md](CONTRIBUTING.md) before submitting logs or patches.

## License and acknowledgements

The original wrapper source and documentation are offered under the [MIT License](LICENSE). Third-party Flash ID utilities, firmware/loader binaries, NAND databases and related assets are **not covered by this license** and are neither bundled nor redistributed here. Credit to Ochkin Vadim and the respective original utility authors. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Project status

v1.3.0 adds a nine-page diagnostic workspace. The CH/CE map and existing controller-specific Flash ID workflows are retained. Windows runtime and hardware testing, additional validated controller profiles and broader parser coverage are planned improvements, not implemented capabilities. This project is independent of the controller manufacturers and original utility authors.
