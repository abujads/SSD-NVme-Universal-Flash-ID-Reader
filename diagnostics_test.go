package main

import (
	"encoding/binary"
	"os"
	"strings"
	"testing"
)

func TestDiagnosticGeometry(t *testing.T) {
	s, e := calculateGeometry("4,2,1,2,256")
	if e != nil || !strings.Contains(s, "256.000 GiB") || !strings.Contains(s, "Estimated dies: 8") {
		t.Fatal(s, e)
	}
	if _, e = calculateGeometry("4,0,1,2,256"); e == nil {
		t.Fatal("zero")
	}
}
func TestSectorBounds(t *testing.T) {
	if n, e := sectorOffset(3, 4096, 512); e != nil || n != 1536 {
		t.Fatal(n, e)
	}
	for _, l := range []uint64{8, ^uint64(0)} {
		if _, e := sectorOffset(l, 4096, 512); e == nil {
			t.Fatal(l)
		}
	}
}
func TestDiagnosticDecode(t *testing.T) {
	a := make([]byte, 512)
	binary.LittleEndian.PutUint16(a[1:3], 300)
	a[5] = 12
	a[160] = 3
	if s := decodeHealth(a); !strings.Contains(s, "26.9 C") || !strings.Contains(s, "Media/data integrity errors: 3") {
		t.Fatal(s)
	}
	if !strings.Contains(searchNAND(starterNAND, "98 3c 98"), "1 matching") {
		t.Fatal("lookup")
	}
	if len(observedNAND("DRIVE MISMATCH")) != 0 {
		t.Fatal("bad target")
	}
}
func TestArchiveNANDReference(t *testing.T) {
	p := os.Getenv("FLASH_ID_ARCHIVE")
	if p == "" {
		t.Skip("reference archive not supplied")
	}
	entries := archiveNAND(p)
	if len(entries) < 5 {
		t.Fatal("too few reference observations", len(entries))
	}
	t.Logf("%d unique NAND ID/description examples imported", len(entries))
	if !strings.Contains(searchNAND(entries, "983C98B376E3081E"), "BiCS4") {
		t.Fatal("missing reference")
	}
}
