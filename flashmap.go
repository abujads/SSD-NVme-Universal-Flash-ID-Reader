package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var coordRE = regexp.MustCompile(`(?i)^Ch\s*(\d+)\s*CE\s*(\d+)$`)
var bankNumRE = regexp.MustCompile(`(?i)^Bank\s*(\d+)$`)
var maskRE = regexp.MustCompile(`(?im)^\s*(Ch|CE)\s+map\s*:\s*0x([0-9a-f]{1,8})[ \t]*\r?$`)

type mapSlot struct{ id, state string }

func slotOf(m []string) mapSlot {
	var vals []string
	allZero, allFF := true, true
	for _, p := range strings.Split(m[2], ",") {
		n, _ := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(p)), "0x"), 16, 8)
		vals = append(vals, fmt.Sprintf("%02X", n))
		allZero = allZero && n == 0
		allFF = allFF && n == 255
	}
	state := "invalid"
	if allZero {
		state = "zero"
	} else if allFF {
		state = "FF"
	} else if len(parseBanks(m[0])) == 1 {
		state = "ID"
	}
	return mapSlot{strings.Join(vals, " "), state}
}
func mergeSlot(old, next mapSlot) mapSlot {
	if old.state == "" {
		return next
	}
	if old.state == "conflict" {
		return old
	}
	if old != next {
		return mapSlot{"", "conflict"}
	}
	return old
}
func maskBits(v uint64) []int {
	var a []int
	for i := 0; i < 32; i++ {
		if v&(uint64(1)<<i) != 0 {
			a = append(a, i)
		}
	}
	return a
}

// Build a display from the original report only; never send hardware commands.
// Bank indices are NOT assumed to correspond to physical channel/CE positions.
func flashMap(s string, n int, exitOK bool) string {
	text, _ := flashMapWithView(s, n, exitOK)
	return text
}

func flashMapWithView(s string, n int, exitOK bool) (string, MapView) {
	found, match := reportDrive(s, n)
	if !match {
		return "FLASH MAP: DRIVE MISMATCH - results discarded.\n", MapView{Kind: "mismatch"}
	}
	var b strings.Builder
	b.WriteString("NAND FLASH MAP / CHANNEL x CE\n")
	if !found || !exitOK {
		b.WriteString("CANDIDATE ONLY - process or target not confirmed.\n")
	}
	slots := map[[2]int]mapSlot{}
	banks := map[int]mapSlot{}
	other := map[string]mapSlot{}
	maxCh, maxCE := -1, -1 // extent follows reported coordinates, not controller maximum
	for _, m := range bankRE.FindAllStringSubmatch(s, -1) {
		v := slotOf(m)
		if c := coordRE.FindStringSubmatch(m[1]); c != nil {
			ch, e1 := strconv.Atoi(c[1])
			ce, e2 := strconv.Atoi(c[2])
			if e1 != nil || e2 != nil || ch > 31 || ce > 31 {
				continue
			}
			key := [2]int{ch, ce}
			slots[key] = mergeSlot(slots[key], v)
			if ch > maxCh {
				maxCh = ch
			}
			if ce > maxCE {
				maxCE = ce
			}
		} else if c := bankNumRE.FindStringSubmatch(m[1]); c != nil {
			i, e := strconv.Atoi(c[1])
			if e == nil {
				banks[i] = mergeSlot(banks[i], v)
			}
		} else {
			k := strings.ToUpper(strings.Join(strings.Fields(m[1]), ""))
			other[k] = mergeSlot(other[k], v)
		}
	}
	masks := map[string]uint64{}
	badMask := false
	for _, m := range maskRE.FindAllStringSubmatch(s, -1) {
		key := strings.ToUpper(m[1])
		v, _ := strconv.ParseUint(m[2], 16, 32)
		if old, ok := masks[key]; ok && old != v {
			badMask = true
		}
		masks[key] = v
	}
	chs, ces := maskBits(masks["CH"]), maskBits(masks["CE"])
	haveMasks := !badMask && len(chs) > 0 && len(ces) > 0
	inferred := false
	if len(slots) == 0 && haveMasks && len(banks) == len(chs)*len(ces) {
		// Only identical, plausible IDs at contiguous bank indices: no bank ordering guess.
		first := banks[0]
		uniform := first.state == "ID"
		for i := 0; i < len(banks); i++ {
			if banks[i] != first {
				uniform = false
			}
		}
		if uniform {
			inferred = true
			for _, ch := range chs {
				for _, ce := range ces {
					slots[[2]int{ch, ce}] = mapSlot{first.id, "inferred"}
					if ch > maxCh {
						maxCh = ch
					}
					if ce > maxCE {
						maxCE = ce
					}
				}
			}
		}
	}
	if haveMasks {
		fmt.Fprintf(&b, "Reported masks: CH=0x%X  CE=0x%X (global masks, not per-slot proof)\n", masks["CH"], masks["CE"])
	} else if badMask {
		b.WriteString("Conflicting masks: no inference permitted.\n")
	}
	switch {
	case inferred:
		b.WriteString("INFERRED from masks + complete uniform bank IDs; not a direct CH/CE read.\n")
	case len(slots) > 0:
		b.WriteString("DIRECT backend-reported CH/CE coordinates.\n")
	default:
		b.WriteString("No reliable CH/CE coordinates; bank IDs remain unmapped.\n")
	}
	if len(slots) > 0 {
		b.WriteString("ID = plausible; zero/FF = explicit response; ? = unreported; ! = invalid/conflict.\n")
		b.WriteString("Unreported cells are not evidence of absent or failed NAND.\n\n")
		width := 25
		for _, v := range slots {
			if len(v.id)+8 > width {
				width = len(v.id) + 8
			}
		}
		for start := 0; start <= maxCh; start += 4 {
			end := start + 3
			if end > maxCh {
				end = maxCh
			}
			fmt.Fprintf(&b, "%-6s", "CE")
			for ch := start; ch <= end; ch++ {
				fmt.Fprintf(&b, "%-*s", width, fmt.Sprintf("CHANNEL %d", ch))
			}
			b.WriteByte('\n')
			for ce := 0; ce <= maxCE; ce++ {
				fmt.Fprintf(&b, "CE%-4d", ce)
				for ch := start; ch <= end; ch++ {
					v := slots[[2]int{ch, ce}]
					cell := "?"
					switch v.state {
					case "ID":
						cell = v.id
					case "inferred":
						cell = "~ " + v.id
					case "zero", "FF":
						cell = v.id + " [" + v.state + "]"
					case "invalid":
						cell = "! " + v.id
					case "conflict":
						cell = "! CONFLICT"
					}
					fmt.Fprintf(&b, "%-*s", width, cell)
				}
				b.WriteByte('\n')
			}
			b.WriteByte('\n')
		}
	}
	view := collectMapView(slots, banks, maxCh, maxCE, inferred, !found || !exitOK, len(masks) > 0 || badMask)
	view.Geometry = geometryFrom(s, view)
	b.WriteString("\n" + view.Geometry.summary())
	if view.Geometry.Warning != "" {
		b.WriteString(view.Geometry.Warning + "\n")
	}
	// Keep all bank IDs, including zeros, without inventing channel assignments.
	if len(banks) > 0 {
		b.WriteString("BANK RESPONSES (original numbering)\n")
		for _, m := range bankRE.FindAllStringSubmatch(s, -1) {
			c := bankNumRE.FindStringSubmatch(m[1])
			if c == nil {
				continue
			}
			i, e := strconv.Atoi(c[1])
			if e != nil {
				continue
			}
			v, ok := banks[i]
			if !ok {
				continue
			}
			fmt.Fprintf(&b, "Bank%02d: %s [%s]\n", i, v.id, v.state)
			delete(banks, i)
		}
	}
	if len(other) > 0 {
		b.WriteString("OTHER UNMAPPED IDs\n")
		for _, m := range bankRE.FindAllStringSubmatch(s, -1) {
			k := strings.ToUpper(strings.Join(strings.Fields(m[1]), ""))
			if v, ok := other[k]; ok {
				fmt.Fprintf(&b, "%s: %s [%s]\n", k, v.id, v.state)
				delete(other, k)
			}
		}
	}
	return b.String(), view
}
