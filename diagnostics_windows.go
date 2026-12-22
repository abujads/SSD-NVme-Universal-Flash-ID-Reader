//go:build windows

package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func verifyDiagnostic(d Drive) error {
	if !d.Verified || d.Boot || d.System {
		return fmt.Errorf("System, boot and unverified disks are protected")
	}
	a, e := listDrives()
	if e != nil {
		return e
	}
	for _, v := range a {
		if sameDrive(d, v) && v.Verified && !v.Boot && !v.System && d.Mounted == v.Mounted && d.LogicalSector == v.LogicalSector {
			return nil
		}
	}
	return fmt.Errorf("Target identity changed or is unavailable")
}
func openDiagnostic(d Drive) (syscall.Handle, error) {
	if e := verifyDiagnostic(d); e != nil {
		return syscall.InvalidHandle, e
	}
	p, e := syscall.UTF16PtrFromString(fmt.Sprintf(`\\.\PhysicalDrive%d`, d.Number))
	if e != nil {
		return syscall.InvalidHandle, e
	}
	h, e := syscall.CreateFile(p, syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if e != nil {
		return h, e
	}
	if e = verifyDiagnostic(d); e != nil {
		syscall.CloseHandle(h)
		return syscall.InvalidHandle, e
	}
	return h, nil
}

// STORAGE_PROPERTY_QUERY + STORAGE_PROTOCOL_SPECIFIC_DATA (10 ULONGs).
// Only documented Identify and NVMe log page requests are issued.
func protocolQuery(h syscall.Handle, property, protocol, typ, request, length uint32) ([]byte, error) {
	b := make([]byte, 48+int(length))
	for i, v := range []uint32{property, 0, protocol, typ, request, 0, 40, length} {
		binary.LittleEndian.PutUint32(b[i*4:], v)
	}
	var ret uint32
	e := syscall.DeviceIoControl(h, 0x002d1400, &b[0], uint32(len(b)), &b[0], uint32(len(b)), &ret, nil)
	if e != nil {
		return nil, e
	}
	if ret < 48 || ret > uint32(len(b)) || binary.LittleEndian.Uint32(b[:4]) != 48 || binary.LittleEndian.Uint32(b[4:8]) != 48 || binary.LittleEndian.Uint32(b[8:12]) != protocol || binary.LittleEndian.Uint32(b[12:16]) != typ {
		return nil, fmt.Errorf("Invalid protocol descriptor")
	}
	offset := uint64(binary.LittleEndian.Uint32(b[24:28]))
	n := uint64(binary.LittleEndian.Uint32(b[28:32]))
	start := 8 + offset
	if offset < 40 || n < uint64(length) || start+n > uint64(ret) {
		return nil, fmt.Errorf("Incomplete protocol data")
	}
	data := append([]byte(nil), b[start:start+uint64(length)]...)
	allZero := true
	allFF := true
	for _, v := range data {
		allZero = allZero && v == 0
		allFF = allFF && v == 255
	}
	if allZero || allFF {
		return nil, fmt.Errorf("Empty or invalid protocol response")
	}
	return data, nil
}

type diagResult struct {
	Text  string
	Blobs map[string][]byte
}

func identifyDiagnostic(d Drive) diagResult {
	r := diagResult{Blobs: map[string][]byte{}}
	h, e := openDiagnostic(d)
	if e != nil {
		r.Text = e.Error()
		return r
	}
	defer syscall.CloseHandle(h)
	query := func(name string, p, t, v, n uint32, dec func([]byte) string) {
		b, e := protocolQuery(h, p, func() uint32 {
			if strings.EqualFold(d.Bus, "NVMe") {
				return 3
			}
			return 2
		}(), t, v, n)
		if e != nil {
			r.Text += name + ": unavailable: " + e.Error() + "\n\n"
			return
		}
		r.Blobs[name+".bin"] = b
		r.Text += dec(b) + "\n"
	}
	switch strings.ToUpper(d.Bus) {
	case "NVME":
		query("NVMe-identify-controller", 49, 1, 1, 4096, decodeNVMe)
		query("NVMe-identify-namespace", 50, 1, 0, 4096, decodeNamespace)
	case "SATA", "ATA":
		query("ATA-identify", 50, 1, 0, 512, decodeATA)
	default:
		r.Text = "Native Identify is enabled only for Windows-reported SATA/ATA/NVMe. USB bridge pass-through is not assumed. Use Flash ID for backend-reported model and bridge information."
	}
	return r
}
func reliabilityDiagnostic(d Drive) string {
	if e := verifyDiagnostic(d); e != nil {
		return e.Error()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	p := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	script := fmt.Sprintf(`$ErrorActionPreference='Stop'; [Console]::OutputEncoding=[System.Text.UTF8Encoding]::new($false); $d=Get-Disk -Number %d; $d | Get-StorageReliabilityCounter | Select-Object Temperature,TemperatureMax,Wear,PowerOnHours,ReadErrorsTotal,ReadErrorsUncorrected,WriteErrorsTotal,WriteErrorsUncorrected,ReadLatencyMax,WriteLatencyMax | Format-List | Out-String -Width 150`, d.Number)
	c := exec.CommandContext(ctx, p, "-NoProfile", "-NonInteractive", "-Command", script)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	b, e := c.CombinedOutput()
	if e != nil {
		return "Windows reliability counters unavailable: " + e.Error() + "\n" + string(b)
	}
	if er := verifyDiagnostic(d); er != nil {
		return "Discarded: " + er.Error()
	}
	return "WINDOWS STORAGE RELIABILITY COUNTERS\nBlank fields = not reported; driver-supplied, not guaranteed complete.\n" + string(b)
}
func healthDiagnostic(d Drive) diagResult {
	r := diagResult{Blobs: map[string][]byte{}}
	if strings.EqualFold(d.Bus, "NVMe") {
		h, e := openDiagnostic(d)
		if e == nil {
			b, e := protocolQuery(h, 50, 3, 2, 2, 512)
			if e == nil {
				r.Text = decodeHealth(b) + "\n"
				r.Blobs["NVMe-health.bin"] = b
			} else {
				r.Text = "NVMe health unavailable: " + e.Error() + "\n"
			}
			syscall.CloseHandle(h)
		} else {
			r.Text = e.Error() + "\n"
		}
	}
	r.Text += reliabilityDiagnostic(d)
	return r
}
func readOne(f *os.File, d Drive, lba uint64) ([]byte, error) {
	off, e := sectorOffset(lba, d.Size, d.LogicalSector)
	if e != nil {
		return nil, e
	}
	if _, e = f.Seek(off, io.SeekStart); e != nil {
		return nil, e
	}
	// Align the buffer for raw device drivers that require sector alignment.
	nSector := int(d.LogicalSector)
	storage := make([]byte, nSector*2)
	delta := int((uintptr(nSector) - uintptr(unsafe.Pointer(&storage[0]))%uintptr(nSector)) % uintptr(nSector))
	b := storage[delta : delta+nSector]
	n, e := f.Read(b)
	if e != nil {
		return nil, e
	}
	if n != len(b) {
		return nil, io.ErrUnexpectedEOF
	}
	return b, nil
}
func sectorDiagnostic(d Drive, lba uint64) diagResult {
	r := diagResult{}
	if _, e := sectorOffset(lba, d.Size, d.LogicalSector); e != nil {
		r.Text = e.Error()
		return r
	}
	h, e := openDiagnostic(d)
	if e != nil {
		r.Text = e.Error()
		return r
	}
	f := os.NewFile(uintptr(h), "PhysicalDrive")
	defer f.Close()
	now := time.Now()
	b, e := readOne(f, d, lba)
	if e != nil {
		r.Text = e.Error()
		return r
	}
	r.Text = fmt.Sprintf("READ-ONLY SECTOR VIEWER\nDisk %d | LBA %d | %d bytes | %s\n\n", d.Number, lba, len(b), time.Since(now)) + hexReport(b)
	r.Blobs = map[string][]byte{fmt.Sprintf("LBA-%d.bin", lba): b}
	return r
}
func stabilityDiagnostic(d Drive, lba uint64) diagResult {
	r := diagResult{}
	if _, e := sectorOffset(lba, d.Size, d.LogicalSector); e != nil {
		r.Text = e.Error()
		return r
	}
	h, e := openDiagnostic(d)
	if e != nil {
		r.Text = e.Error()
		return r
	}
	f := os.NewFile(uintptr(h), "PhysicalDrive")
	defer f.Close()
	r.Text = "READ DIAGNOSTICS / up to 4 consecutive sectors; no retries\nNot a surface scan or benchmark. Driver caching may affect timing.\n\n"
	for i := uint64(0); i < 4; i++ {
		if _, e := sectorOffset(lba+i, d.Size, d.LogicalSector); e != nil {
			break
		}
		now := time.Now()
		_, e := readOne(f, d, lba+i)
		elapsed := time.Since(now)
		if e != nil {
			r.Text += fmt.Sprintf("LBA %d: ERROR %v (%s); stopped\n", lba+i, e, elapsed)
			break
		}
		r.Text += fmt.Sprintf("LBA %d: read OK (%s)\n", lba+i, elapsed)
		if elapsed > 2*time.Second {
			r.Text += "Slow response; stopped without retry.\n"
			break
		}
	}
	return r
}
