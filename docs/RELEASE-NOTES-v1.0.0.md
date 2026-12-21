# Intersoft Universal Flash ID v1.0.0

First public-ready Windows x64 release of a unified SSD/NVMe Flash ID front end for data recovery labs.

- 17 external backend profiles covering SMI, Phison, Realtek, Marvell, Maxio, JMicron and Yeestor/SiliconGo.
- SATA, NVMe and compatible USB bridges, with controller-specific ROM/GDP options.
- Physical disk selection, pre-run identity checks, hash-verified backend extraction and bank-wise NAND reports.
- Native Go Win32 GUI and no external Go modules.

**Download:** `Intersoft-Universal-Flash-ID-v1.0.0-Windows-x64.zip`.

**Required:** separately obtained compatible original `Flash ID.zip` beside the EXE; third-party utilities are not distributed. Test on spare drives first; the external tools are not guaranteed read-only.

**Validation:** Offline tests, extraction of all 17 profiles from the reference archive, and Windows x64 cross-compilation passed. Live Windows GUI and physical hardware tests are pending.

Contributors are welcome to submit sanitized reports, documented compatibility findings and improvements.
