package main

import (
	"fmt"
	"sort"
)

// Structured display model. Coordinates in an estimated view are a user-visible
// bank-order convention only, never an assertion about physical NAND wiring.
type MapCell struct {
	Channel, CE, Bank int
	ID, State         string
}
type MapBank struct {
	Index     int
	ID, State string
}
type MapView struct {
	Kind          string
	Candidate     bool
	MasksPresent  bool
	Channels, CEs int
	Cells         []MapCell
	Banks         []MapBank
	Geometry      NANDGeometry
}

func collectMapView(slots map[[2]int]mapSlot, banks map[int]mapSlot, maxCh, maxCE int, inferred, candidate, masksPresent bool) MapView {
	v := MapView{Kind: "unmapped", Candidate: candidate, MasksPresent: masksPresent, Channels: maxCh + 1, CEs: maxCE + 1}
	if len(slots) > 0 {
		v.Kind = "direct"
		if inferred {
			v.Kind = "mask-inferred"
		}
	}
	for key, s := range slots {
		v.Cells = append(v.Cells, MapCell{key[0], key[1], -1, s.id, s.state})
	}
	for i, s := range banks {
		v.Banks = append(v.Banks, MapBank{i, s.id, s.state})
	}
	sort.Slice(v.Cells, func(i, j int) bool {
		a, b := v.Cells[i], v.Cells[j]
		if a.CE != b.CE {
			return a.CE < b.CE
		}
		return a.Channel < b.Channel
	})
	sort.Slice(v.Banks, func(i, j int) bool { return v.Banks[i].Index < v.Banks[j].Index })
	return v
}

func (v MapView) canEstimate() bool {
	return v.Kind == "unmapped" && !v.MasksPresent && len(v.Banks) > 0
}

func (v MapView) estimate(channels int) MapView {
	if !v.canEstimate() || channels < 1 || channels > 32 {
		return v
	}
	// Do not silently omit out-of-range bank indices.
	for _, b := range v.Banks {
		if b.Index < 0 || b.Index/channels >= 32 {
			return v
		}
	}
	v.Kind = "bank-estimated"
	v.Channels = channels
	v.CEs = 4
	v.Cells = nil
	for _, b := range v.Banks {
		ce := b.Index / channels
		if ce >= v.CEs {
			v.CEs = ce + 1
		}
		v.Cells = append(v.Cells, MapCell{b.Index % channels, ce, b.Index, b.ID, b.State})
	}
	return v
}
func (v MapView) at(ch, ce int) MapCell {
	for _, c := range v.Cells {
		if c.Channel == ch && c.CE == ce {
			return c
		}
	}
	return MapCell{Channel: ch, CE: ce, Bank: -1, State: "unreported"}
}
func (v MapView) title() string {
	var s string
	switch v.Kind {
	case "direct":
		s = "DIRECT - backend-reported coordinates"
	case "mask-inferred":
		s = "MASK-INFERRED - not directly confirmed"
	case "bank-estimated":
		s = fmt.Sprintf("ESTIMATED ONLY - assumes %d channels, CH first; not physical wiring", v.Channels)
	case "mismatch":
		return "DRIVE MISMATCH - results discarded"
	default:
		s = "UNMAPPED - physical coordinates not supplied"
	}
	if v.Candidate {
		s = "CANDIDATE / " + s
	}
	return s
}
