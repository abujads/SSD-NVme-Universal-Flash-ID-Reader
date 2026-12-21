package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBankParser(t *testing.T) {
	s := `Drive : 1(USB)
Controller : SM2259XT2
Bank00: 0x9b,0xc3,0x48,0x25,0x10,0x0,0x0,0x0 - YMTC 64L TLC
Bank01: 0x0,0x0,0x0,0x0,0x0,0x0
Bank02: 0xff,0xff,0xff,0xff,0xff,0xff
Bank03: 0x9b,0x9b,0x9b,0x9b,0x9b,0x9b
Bank04: 0x9b,0x00,0x00,0x00,0x00,0x00
Bank05: 12 2 0 0
Ch0CE0: 0x98,0xde,0xa4,0x82,0x76,0x56,0xc - Toshiba
FID : 0x98,0xde,0xa4,0x82,0x76,0x56,0xc - Toshiba
FlashID: 0x2c,0xc3,0x8,0x32,0xea,0x30,0x0,0x0 - Micron
Bank00: 0x9b,0xc3,0x48,0x25,0x10,0x0,0x0,0x0 - YMTC 64L TLC
`
	a := parseBanks(s)
	if len(a) != 4 {
		t.Fatalf("expected 4 valid unique records, got %+v", a)
	}
	if a[0].ID != "9BC3482510000000" {
		t.Fatal(a[0])
	}
	if !strings.Contains(summary(s, 1, true), "NAND IDs REPORTED") {
		t.Fatal("success classification")
	}
	if !strings.Contains(summary(s, 2, true), "DRIVE MISMATCH") {
		t.Fatal("wrong target")
	}
	if !strings.Contains(summary(s, 1, false), "CANDIDATE") {
		t.Fatal("failed process")
	}
	if !strings.Contains(summary("Bank00: 0x0,0x0,0x0,0x0", 1, true), "NO PLAUSIBLE") {
		t.Fatal("empty ID")
	}
	if !strings.Contains(summary("Bank00: 0x9b,0xc3,0x48,0x25", 1, true), "CANDIDATE") {
		t.Fatal("missing drive")
	}
}
func TestCatalog(t *testing.T) {
	es := catalog()
	if len(es) != 17 {
		t.Fatalf("got %d", len(es))
	}
	seen := map[string]bool{}
	for _, e := range es {
		if seen[e.ID] || len(e.SHA256) != 64 {
			t.Fatalf("bad catalog %s", e.ID)
		}
		seen[e.ID] = true
		if (e.ID == "mv1160_flash_id" || e.ID == "phison_e7_flash_id" || e.ID == "maxio_nvme_fid") && e.Bus != "NVMe" {
			t.Fatal("protocol exception missing")
		}
	}
	d := Drive{Bus: "USB", Model: "SM59XT2A-80-10000001"}
	ordered := engineOrder(es, d, "SATA")
	if len(ordered) < 2 || ordered[0].Family != "SMI" || ordered[1].Family != "SMI" {
		t.Fatal("SMI model hint")
	}
	for _, e := range ordered {
		if e.ID == "phison_nvme_flash_id2" || e.Bus == "NVMe" {
			t.Fatal("wrong transport")
		}
	}
}
func TestExtractEveryEngine(t *testing.T) {
	path := os.Getenv("FLASH_ID_ARCHIVE")
	if path == "" {
		t.Skip("set FLASH_ID_ARCHIVE to original archive")
	}
	for _, e := range catalog() {
		t.Run(e.ID, func(t *testing.T) {
			d := t.TempDir()
			p, err := extractEngine(path, d, e)
			if err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(p)
			if err != nil || len(b) < 2 || string(b[:2]) != "MZ" {
				t.Fatal("invalid PE")
			}
			for _, a := range e.Deps {
				if _, err := os.Stat(filepath.Join(d, filepath.Base(a.Path))); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := os.Stat(filepath.Join(d, "gdp.bin")); !os.IsNotExist(err) {
				t.Fatal("unexpected stale GDP")
			}
		})
	}
}
func TestIdentity(t *testing.T) {
	d := Drive{Number: 1, Model: "SMI", Bus: "USB", Size: 1073479680}
	other := d
	other.Size++
	if sameDrive(d, other) {
		t.Fatal("size changed")
	}
	other = d
	other.Serial = "different"
	if sameDrive(d, other) {
		t.Fatal("serial changed")
	}
	if !sameDrive(d, d) {
		t.Fatal("identity")
	}
}
