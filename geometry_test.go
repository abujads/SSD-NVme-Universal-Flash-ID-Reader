package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestGeometryCL1(t *testing.T) {
	var s strings.Builder
	s.WriteString("Drive : 2(USB)\n")
	for i := 0; i < 8; i++ {
		fmt.Fprintf(&s, "Bank%02d: 0x98,0x3c,0x98,0xb3,0x76,0xe3,0x8,0x1e - Toshiba 96L BiCS4 TLC 16k 256Gb/CE 256Gb/die 2Plane/die\n", i)
	}
	s.WriteString("Channel: 4\nCE : 2\nPlane : 2\nDie/Ce : 1\nCh map : 0x0F\nCE map : 0x03\nPages/Block : 1152(384)\n")
	txt, v := flashMapWithView(s.String(), 2, true)
	g := v.Geometry
	if v.Channels != 4 || v.CEs != 2 || g.TotalDies != 8 || g.TotalPlanes != 16 || g.RawGiB != 256 || g.CEPerChannel != 2 || strings.Contains(txt, "CE2 ") {
		t.Fatalf("%+v %+v %s", v, g, txt)
	}
	_, bad := flashMapWithView(s.String()+"CE: 4\n", 2, true)
	if bad.Geometry.TotalDies != 0 || bad.Geometry.Warning == "" {
		t.Fatal(bad)
	}
	_, mismatch := flashMapWithView(s.String(), 3, true)
	if mismatch.Geometry.TotalDies != 0 {
		t.Fatal(mismatch)
	}
}
