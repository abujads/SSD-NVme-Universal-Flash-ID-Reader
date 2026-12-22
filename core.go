package main

import (
	"archive/zip"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

//go:embed engines.json
var catalogJSON []byte

type Asset struct{ Path, SHA256 string }
type Engine struct {
	ID, Title, Bus, Note, Pattern, Flags, Family, Path, SHA256 string
	Deps                                                       []Asset
}

func catalog() []Engine {
	var e []Engine
	if err := json.Unmarshal(catalogJSON, &e); err != nil {
		panic(err)
	}
	return e
}

type Drive struct {
	Number                                       int
	Model, Bus, Serial, UniqueID, Path, Firmware string
	Size, LogicalSector                          uint64
	Boot, System, Verified                       bool
	Mounted                                      string
}

func (d Drive) label() string {
	protect := ""
	if !d.Verified || d.Boot || d.System {
		protect = " [PROTECTED]"
	}
	return fmt.Sprintf("Disk %d | %s | %s | %.2f GB%s", d.Number, d.Model, d.Bus, float64(d.Size)/1e9, protect)
}
func sameDrive(a, b Drive) bool {
	return a.Number == b.Number && a.Model == b.Model && a.Bus == b.Bus && a.Serial == b.Serial && a.UniqueID == b.UniqueID && a.Path == b.Path && a.Size == b.Size && a.LogicalSector == b.LogicalSector && a.Firmware == b.Firmware
}
func compatible(e Engine, bus string, d Drive) bool {
	if e.Bus == "Both" {
		return bus == "NVMe" || (bus == "SATA" && strings.EqualFold(d.Bus, "SATA"))
	}
	return e.Bus == bus
}
func recommend(e Engine, d Drive) bool {
	ok, _ := regexp.MatchString("(?i)"+e.Pattern, d.Model)
	return ok
}
func engineOrder(es []Engine, d Drive, bus string) []Engine {
	var out []Engine
	for _, e := range es {
		if compatible(e, bus, d) {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return recommend(out[i], d) && !recommend(out[j], d) })
	return out
}

// Strictly parse explicit hexadecimal IDs, never decimal defect counters or SMART fields.
var bankRE = regexp.MustCompile(`(?im)^\s*(Bank\s*\d+(?:/\d+)?|Ch\s*\d+\s*CE\s*\d+|Flash\s*ID|FID(?:\s*\d+)?)\s*:\s*((?:0x[0-9a-f]{1,2}\s*,\s*){3,15}0x[0-9a-f]{1,2})\s*(?:-\s*([^\r\n]*))?\s*$`)
var driveRE = regexp.MustCompile(`(?im)^\s*Drive\s*:\s*(\d+)\s*(?:\([^\r\n]*\))?\s*$`)
var modelRE = regexp.MustCompile(`(?im)^\s*(Controller|Model|Fw|Firmware|Bridge|LBA Size|Size|NAND string|NandInfo|Flash params)\s*:\s*([^\r\n]+)`)

type Bank struct{ Location, ID, Description string }

func parseBanks(s string) []Bank {
	var out []Bank
	seen := map[string]bool{}
	for _, m := range bankRE.FindAllStringSubmatch(s, -1) {
		var bytes []byte
		for _, v := range strings.Split(m[2], ",") {
			n, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(v)), "0x"), 16, 8)
			if err != nil {
				bytes = nil
				break
			}
			bytes = append(bytes, byte(n))
		}
		if len(bytes) < 4 || bytes[0] == 0 || bytes[0] == 255 {
			continue
		}
		varied := false
		useful := 0
		for _, b := range bytes {
			if b != bytes[0] {
				varied = true
			}
			if b != 0 && b != 255 {
				useful++
			}
		}
		if !varied || useful < 3 {
			continue
		}
		loc := strings.ToUpper(strings.Join(strings.Fields(m[1]), ""))
		id := strings.ToUpper(hex.EncodeToString(bytes))
		key := loc + ":" + id
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, Bank{loc, id, strings.TrimSpace(m[3])})
	}
	return out
}
func reportDrive(s string, n int) (found, match bool) {
	match = true
	for _, m := range driveRE.FindAllStringSubmatch(s, -1) {
		found = true
		i, _ := strconv.Atoi(m[1])
		if i != n {
			match = false
		}
	}
	return
}
func summary(s string, n int, exitOK bool) string {
	banks := parseBanks(s)
	found, match := reportDrive(s, n)
	var b strings.Builder
	switch {
	case !match:
		b.WriteString("DRIVE MISMATCH - discard results\n")
	case len(banks) == 0:
		b.WriteString("NO PLAUSIBLE NAND ID - not identified\n")
	case !exitOK || !found:
		b.WriteString("CANDIDATE NAND IDs - incomplete process or report target not confirmed\n")
	default:
		b.WriteString("NAND IDs REPORTED - plausible backend responses (not independently verified)\n")
	}
	for _, m := range modelRE.FindAllStringSubmatch(s, -1) {
		line := strings.TrimSpace(m[1]) + ": " + strings.TrimSpace(m[2])
		if !strings.Contains(b.String(), line+"\n") {
			b.WriteString(line + "\n")
		}
	}
	fmt.Fprintf(&b, "\n%d unique location/ID records (not a physical chip count)\n", len(banks))
	for _, v := range banks {
		fmt.Fprintf(&b, "%-12s %-32s %s\n", v.Location, v.ID, v.Description)
	}
	return b.String()
}

// Materialize only exact, hash-checked files from the supplied archive in a fresh session directory.
func extractEngine(archive, dir string, e Engine) (string, error) {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return "", err
	}
	defer zr.Close()
	indexed := map[string]*zip.File{}
	for _, f := range zr.File {
		if _, ok := indexed[f.Name]; ok {
			return "", fmt.Errorf("duplicate archive entry: %s", f.Name)
		}
		indexed[f.Name] = f
	}
	assets := append([]Asset{{e.Path, e.SHA256}}, e.Deps...)
	for _, a := range assets {
		f := indexed[a.Path]
		if f == nil {
			return "", fmt.Errorf("archive file absent: %s", a.Path)
		}
		if f.UncompressedSize64 > 32*1024*1024 {
			return "", fmt.Errorf("archive entry too large")
		}
		r, err := f.Open()
		if err != nil {
			return "", err
		}
		data, err := io.ReadAll(io.LimitReader(r, 32*1024*1024+1))
		r.Close()
		if err != nil {
			return "", err
		}
		sum := fmt.Sprintf("%x", sha256.Sum256(data))
		if !strings.EqualFold(sum, a.SHA256) {
			return "", fmt.Errorf("SHA-256 mismatch: %s", a.Path)
		}
		if err = os.WriteFile(filepath.Join(dir, filepath.Base(a.Path)), data, 0600); err != nil {
			return "", err
		}
	}
	return filepath.Join(dir, filepath.Base(e.Path)), nil
}
