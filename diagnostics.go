package main

import (
	"archive/zip"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"path/filepath"
	"strconv"
	"strings"
)

// All geometry values are explicitly supplied; this does not infer package count.
func calculateGeometry(input string) (string, error) {
	f := strings.FieldsFunc(input, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
	if len(f) != 5 {
		return "", fmt.Errorf("Enter five integers: channels, CE/channel, dies/CE, planes/die, Gbit/die")
	}
	var a [5]uint64
	for i, s := range f {
		n, e := strconv.ParseUint(s, 10, 64)
		if e != nil || n == 0 || (i < 4 && n > 32) || (i == 4 && n > 16384) {
			return "", fmt.Errorf("Invalid geometry value: %s", s)
		}
		a[i] = n
	}
	dies := a[0] * a[1] * a[2]
	planes := dies * a[3]
	raw := float64(dies*a[4]) / 8
	return fmt.Sprintf("GEOMETRY CALCULATOR (manual inputs)\n\nChannels: %d\nCE/channel: %d\nDies/CE: %d\nPlanes/die: %d\nDie density: %d Gbit (binary NAND convention)\n\nEstimated dies: %d\nEstimated planes: %d\nRaw capacity: %.3f GiB / %.3f GB\n\nAssumes a fully populated rectangular topology. Physical package count is unknown.\n", a[0], a[1], a[2], a[3], a[4], dies, planes, raw, raw*1073741824/1e9), nil
}
func sectorOffset(lba, size, sector uint64) (int64, error) {
	if sector < 512 || sector > 65536 || sector&(sector-1) != 0 || size < sector || lba >= size/sector || lba > uint64(1<<63-1)/sector {
		return 0, fmt.Errorf("LBA outside disk or logical sector size unavailable")
	}
	return int64(lba * sector), nil
}
func hexReport(b []byte) string { return hex.Dump(b) }
func ataString(b []byte) string {
	v := append([]byte(nil), b...)
	for i := 0; i+1 < len(v); i += 2 {
		v[i], v[i+1] = v[i+1], v[i]
	}
	return cleanText(v)
}
func cleanText(b []byte) string {
	return strings.Trim(strings.ToValidUTF8(string(b), "?"), " \x00\r\n")
}
func decodeATA(b []byte) string {
	if len(b) < 512 {
		return "Incomplete ATA Identify"
	}
	return fmt.Sprintf("ATA IDENTIFY\nModel: %s\nSerial: %s\nFirmware: %s\n48-bit LBA support: %t\nLBA48 sectors (if supported): %d\n\n", ataString(b[54:94]), ataString(b[20:40]), ataString(b[46:54]), binary.LittleEndian.Uint16(b[166:168])&(1<<10) != 0, binary.LittleEndian.Uint64(b[200:208]))
}
func decodeNVMe(b []byte) string {
	if len(b) < 4096 {
		return "Incomplete NVMe Identify Controller"
	}
	return fmt.Sprintf("NVMe IDENTIFY CONTROLLER\nPCI VID: %04X\nModel: %s\nSerial: %s\nFirmware: %s\nNamespace count: %d\n", binary.LittleEndian.Uint16(b[:2]), cleanText(b[24:64]), cleanText(b[4:24]), cleanText(b[64:72]), binary.LittleEndian.Uint32(b[516:520]))
}
func decodeNamespace(b []byte) string {
	if len(b) < 4096 {
		return "Incomplete NVMe namespace"
	}
	return fmt.Sprintf("NVMe IDENTIFY NAMESPACE (selected device)\nSize (logical blocks): %d\nCapacity (logical blocks): %d\nUtilization (logical blocks): %d\n", binary.LittleEndian.Uint64(b[:8]), binary.LittleEndian.Uint64(b[8:16]), binary.LittleEndian.Uint64(b[16:24]))
}
func le128(b []byte) string {
	a := append([]byte(nil), b...)
	for i, j := 0, len(a)-1; i < j; i, j = i+1, j-1 {
		a[i], a[j] = a[j], a[i]
	}
	return new(big.Int).SetBytes(a).String()
}
func decodeHealth(b []byte) string {
	if len(b) < 512 {
		return "Incomplete NVMe SMART log"
	}
	temp := binary.LittleEndian.Uint16(b[1:3])
	t := "not reported"
	if temp != 0 && temp != 65535 {
		t = fmt.Sprintf("%.1f C", float64(temp)-273.15)
	}
	return fmt.Sprintf("NVMe SMART / HEALTH\nCritical warning flags: 0x%02X\nTemperature: %s\nAvailable spare: %d%%\nSpare threshold: %d%%\nPercentage used: %d%%\nData units read: %s\nData units written: %s\nPower cycles: %s\nPower-on hours: %s\nUnsafe shutdowns: %s\nMedia/data integrity errors: %s\nError log entries: %s\n", b[0], t, b[3], b[4], b[5], le128(b[32:48]), le128(b[48:64]), le128(b[112:128]), le128(b[128:144]), le128(b[144:160]), le128(b[160:176]), le128(b[176:192]))
}

type NANDEntry struct{ ID, Description, Source string }

var starterNAND = []NANDEntry{{"983C98B376E3081E", "Toshiba 96L BiCS4 TLC 16k 256Gb/CE 256Gb/die 2Plane/die", "User-supplied SSSTC SM2263XT backend report; not independently verified"}}

func normalizeID(s string) string {
	s = strings.ToUpper(s)
	s = strings.ReplaceAll(s, "0X", "")
	return strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' || r == ',' || r == ':' || r == '\t' {
			return -1
		}
		return r
	}, s)
}
func searchNAND(entries []NANDEntry, q string) string {
	var b strings.Builder
	q = strings.TrimSpace(q)
	n := 0
	for _, e := range entries {
		if q == "" || strings.Contains(strings.ToUpper(e.ID), normalizeID(q)) || strings.Contains(strings.ToLower(e.Description), strings.ToLower(q)) {
			fmt.Fprintf(&b, "%s\n%s\nSource: %s\n\n", e.ID, e.Description, e.Source)
			n++
		}
	}
	return fmt.Sprintf("LOCAL NAND REFERENCE / %d matching records\nObservations, not certified part-number or firmware compatibility.\n\n", n) + b.String()
}
func observedNAND(report string) []NANDEntry {
	if !strings.HasPrefix(strings.TrimSpace(report), "Target:") || !strings.Contains(report, "\nNAND IDs REPORTED -") {
		return nil
	}
	_, raw, ok := strings.Cut(report, "\nRAW BACKEND OUTPUT\n")
	if !ok {
		return nil
	}
	var out []NANDEntry
	seen := map[string]bool{}
	for _, b := range parseBanks(raw) {
		key := b.ID + "|" + b.Description
		if b.Description != "" && !seen[key] {
			seen[key] = true
			out = append(out, NANDEntry{b.ID, b.Description, "Local backend observation; not independently verified"})
		}
	}
	return out
}

// Pull example observations from the user's own reference archive. This is not
// extraction of an executable's proprietary internal NAND database.
func archiveNAND(path string) []NANDEntry {
	z, e := zip.OpenReader(path)
	if e != nil {
		return nil
	}
	defer z.Close()
	var out []NANDEntry
	seen := map[string]bool{}
	budget := int64(2 * 1024 * 1024)
	for _, f := range z.File {
		name := filepath.Base(f.Name)
		if !strings.HasSuffix(strings.ToLower(name), "readme.txt") || f.UncompressedSize64 > 256*1024 || budget <= 0 {
			continue
		}
		r, e := f.Open()
		if e != nil {
			continue
		}
		b, e := io.ReadAll(io.LimitReader(r, min(budget, 256*1024)+1))
		r.Close()
		budget -= int64(len(b))
		if e != nil || len(b) > 256*1024 {
			continue
		}
		for _, v := range parseBanks(strings.ToValidUTF8(string(b), "?")) {
			if v.Description == "" || len(v.Description) > 300 {
				continue
			}
			key := v.ID + "|" + v.Description
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, NANDEntry{v.ID, v.Description, "Example from user-supplied archive: " + name + "; not independently verified"})
		}
	}
	return out
}
