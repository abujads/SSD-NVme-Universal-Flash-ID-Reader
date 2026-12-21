# Contributing

Please open an issue describing the proposed change or observed failure. Include the Windows version, physical connection (SATA, PCIe/NVMe or bridge model), controller marking, firmware, operator-selected mode, backend profile, and sanitized output. Remove serial numbers, customer names, paths and other identifying information. Never share customer data or disk images.

For code changes, run `gofmt`, `go test -count=1 ./...` and the Windows x64 build. If changing a parser, provide a synthetic or permission-cleared report fixture and a regression test. If changing backend metadata, include documentation and evidence of model, mode and transport compatibility. Do not add speculative live vendor commands or automatic probing. Do not attach third-party binaries, loaders, archives or proprietary documentation without permission.

Use spare disks, record any side effects, and distinguish offline verification from actual hardware results. Contributions should be original or appropriately licensed for redistribution under the project's MIT license.
