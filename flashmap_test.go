package main

import (
	"strings"
	"testing"
)

func TestFlashMap(t *testing.T) {
	id := "0x89,0xd4,0xc,0x32,0xaa,0x0"
	explicit := "Drive : 1(NVME)\nCh0CE0: " + id + "\nCh3CE0: " + id + "\nCh0CE1: 0x0,0x0,0x0,0x0,0x0,0x0\nCh3CE1: 0xff,0xff,0xff,0xff\nCh2CE2: 12 34 56 78\n"
	a := flashMap(explicit, 1, true)
	for _, v := range []string{"DIRECT", "CHANNEL 3", "89 D4 0C 32 AA 00", "[zero]", "[FF]", "?"} {
		if !strings.Contains(a, v) {
			t.Fatal(v, a)
		}
	}
	if strings.Contains(a, "INFERRED") {
		t.Fatal(a)
	}
	if strings.Contains(flashMap(explicit, 2, true), "89 D4") {
		t.Fatal("wrong disk exposed")
	}
	if !strings.Contains(flashMap(explicit, 1, false), "CANDIDATE ONLY") {
		t.Fatal("failed run")
	}
	banks := "Drive : 1(NVME)\nBank00: " + id + "\nBank01: " + id + "\nBank02: " + id + "\nBank03: " + id + "\n"
	masks := "Ch map : 0x0F\nCE map : 0x01\n"
	b := flashMap(banks+masks, 1, true)
	if !strings.Contains(b, "INFERRED") || strings.Count(b, "~ 89 D4") != 4 {
		t.Fatal(b)
	}
	for _, s := range []string{banks, banks + masks + "CE map: 0x02\n", banks + masks + "Bank03: 0x98,0xde,0xa4,0x82\n", banks + "Ch map: 0x0F\nCE map: 0x03\n"} {
		b = flashMap(s, 1, true)
		if strings.Contains(b, "~ 89") || !strings.Contains(b, "unmapped") {
			t.Fatal(b)
		}
	}
	c := flashMap(explicit+"Ch0CE0: 0x98,0xde,0xa4,0x82\n", 1, true)
	if !strings.Contains(c, "! CONFLICT") {
		t.Fatal(c)
	}
}
