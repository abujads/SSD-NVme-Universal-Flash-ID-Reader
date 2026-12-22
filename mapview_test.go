package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestMapViewScreenshotRegression(t *testing.T) {
	var s strings.Builder
	s.WriteString("Drive : 1(USB)\n")
	for i := 0; i < 5; i++ {
		fmt.Fprintf(&s, "Bank%02d: 0x2c,0xb4,0x78,0x32,0xaa,0x05,0x00,0x00\n", i)
	}
	text, v := flashMapWithView(s.String(), 1, false)
	if !v.Candidate || v.Kind != "unmapped" || len(v.Banks) != 5 || !strings.Contains(text, "CANDIDATE ONLY") {
		t.Fatal(v, text)
	}
	e := v.estimate(4)
	if e.Kind != "bank-estimated" || !e.Candidate || e.Channels != 4 || e.CEs != 4 || !strings.Contains(e.title(), "ESTIMATED ONLY") {
		t.Fatal(e)
	}
	for ch := 0; ch < 4; ch++ {
		c := e.at(ch, 0)
		if c.Bank != ch || c.ID != "2C B4 78 32 AA 05 00 00" {
			t.Fatal(c)
		}
	}
	if c := e.at(0, 1); c.Bank != 4 || c.State != "ID" {
		t.Fatal(c)
	}
	if e.at(1, 1).State != "unreported" {
		t.Fatal("unreported must not become zero")
	}
	if v.Kind != "unmapped" || len(v.Cells) != 0 {
		t.Fatal("strict view changed")
	}
	if e2 := v.estimate(2); e2.at(0, 2).Bank != 4 {
		t.Fatal(e2)
	}
	bytes, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var decoded MapView
	if json.Unmarshal(bytes, &decoded) != nil || decoded.estimate(4).at(0, 1).Bank != 4 {
		t.Fatal(decoded)
	}
}
func TestMapViewEvidencePrecedence(t *testing.T) {
	id := "0x89,0xd4,0xc,0x32,0xaa,0x0"
	raw := "Drive : 1(NVME)\nCh3CE0: " + id + "\nCh0CE1: 0x0,0x0,0x0,0x0,0x0,0x0\nBank00: " + id + "\n"
	_, v := flashMapWithView(raw, 1, true)
	if v.Kind != "direct" || v.Candidate || v.canEstimate() || v.at(3, 0).State != "ID" || v.at(0, 1).State != "zero" || v.at(1, 1).State != "unreported" {
		t.Fatal(v)
	}
	_, bad := flashMapWithView(raw, 2, true)
	if bad.Kind != "mismatch" || len(bad.Banks) > 0 || bad.canEstimate() {
		t.Fatal(bad)
	}
	_, mask := flashMapWithView("Drive : 1(NVME)\nBank00: "+id+"\nCh map: 0x01\nCE map: 0x01\n", 1, true)
	if mask.Kind != "mask-inferred" || mask.canEstimate() {
		t.Fatal(mask)
	}
	_, partial := flashMapWithView("Drive : 1(NVME)\nBank00: "+id+"\nCh map: 0x03\nCE map: 0x01\n", 1, true)
	if partial.Kind != "unmapped" || partial.canEstimate() {
		t.Fatal(partial)
	}
	_, gap := flashMapWithView("Drive : 1(USB)\nBank04: "+id+"\nBank06: 0xff,0xff,0xff,0xff\n", 1, true)
	e := gap.estimate(4)
	if e.at(0, 0).State != "unreported" || e.at(0, 1).Bank != 4 || e.at(2, 1).State != "FF" {
		t.Fatal(e)
	}
	_, conflict := flashMapWithView("Drive : 1(USB)\nBank00: "+id+"\nBank00: 0x98,0xde,0xa4,0x82\n", 1, true)
	if conflict.estimate(4).at(0, 0).State != "conflict" {
		t.Fatal(conflict)
	}
}
