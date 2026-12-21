# Controller backend inventory

Exact executable profiles from the reference archive. Profile availability does not guarantee hardware compatibility.

| Profile | Protocol | Controller family | Notes |
| --- | --- | --- | --- |
| `jm_fid` | SATA | JMicron / Maxiotek / Maxio SATA | ROM needs exact GDP file; changes mode and uploads GDP; MAS1102 unsupported |
| `maxio_nvme_fid` | NVMe | Maxio NVMe | ROM mode unsupported; limited GDP mode; locked firmware may fail |
| `mv1120_flash_id` | SATA | Marvell 88NV1120 SATA | ROM support not established; firmware restrictions |
| `mv1160_flash_id` | NVMe | Marvell 88NV1160 NVMe | NVMe despite archive name; ROM support not established |
| `phison_e7_flash_id` | NVMe | Phison E-series NVMe | Selected ROM models supported; standard driver limitations |
| `phison_flash_id(pciide)` | SATA | Phison legacy SATA IDE | IDE-specific variant; no automatic driver changes |
| `phison_flash_id` | SATA | Phison S5/S8/S9/S10/S11 SATA | May unlock vendor commands; d disables defect/erase-count lists |
| `phison_nvme_flash_id` | NVMe | Phison legacy NVMe DLL | Legacy driver requirements; limited locked firmware support |
| `phison_nvme_flash_id2` | Both | Phison NVMe DLL v2 / direct SATA S12/S13 | Also direct SATA PS3112/13; may unlock vendor access; no USB SATA |
| `phison_s12_flash_id` | SATA | Phison S12/S13 SATA | ROM controller only, no ROM FID; locked firmware may fail |
| `rtl_flash_id` | SATA | Realtek SATA | RTS57xx/RL6468 SATA; ROM support not established |
| `rtl_nvme_flash_id` | NVMe | Realtek NVMe | RTS5762/3/5/6; RTS5760 unsupported; ROM not established |
| `sg_flash_id` | SATA | Yeestor / SiliconGo SATA | YS908x; firmware mode only, ROM unsupported |
| `smi_flash_id_ata` | SATA | Silicon Motion SATA / ATA | SM224x/225x; ROM mode with explicit u |
| `smi_flash_id_usb` | SATA | Silicon Motion USB / legacy SATA | ROM mode with explicit u; may temporarily write sector 21930; non-UASP bridge |
| `smi_sd_flash_id` | SD | Silicon Motion SD / MMC | SD/MMC only; not an SSD reader |
| `smi_nvme_flash_id` | NVMe | Silicon Motion NVMe | ROM mode supported on documented models; bridge/driver dependent |
