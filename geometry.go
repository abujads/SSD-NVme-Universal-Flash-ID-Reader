package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Geometry comes from backend text, not the GUI's assumed bank order. Zero
// means unknown. Conflicting duplicated fields are suppressed, not averaged.
type NANDGeometry struct {
	ChannelCount, CEPerChannel, PlanesPerDie, DiesPerCE int
	DieGbit                                             int
	RawGiB, TotalDies, TotalPlanes                      int
	PagesPerBlock, NAND, Warning                        string
}

var geomRE = regexp.MustCompile(`(?im)^[ \t]*(Channel|CE|Plane|Die/Ce)[ \t]*:[ \t]*(\d+)[ \t]*\r?$`)
var densityRE = regexp.MustCompile(`(?i)\b(\d+)\s*Gb/die\b`)
var pagesRE = regexp.MustCompile(`(?im)^[ \t]*Pages/Block[ \t]*:[ \t]*([0-9]+(?:[ \t]*\([0-9]+\))?)[ \t]*\r?$`)

func geometryFrom(s string, v MapView) NANDGeometry {
	var g NANDGeometry
	if v.Kind == "mismatch" {
		return g
	}
	values := map[string]int{}
	conflicts := map[string]bool{}
	for _, m := range geomRE.FindAllStringSubmatch(s, -1) {
		key := strings.ToLower(m[1])
		n, e := strconv.Atoi(m[2])
		if e != nil || n < 1 || n > 32 {
			conflicts[key] = true
			continue
		}
		if old := values[key]; old != 0 && old != n {
			conflicts[key] = true
		}
		values[key] = n
	}
	for k := range conflicts {
		delete(values, k)
	}
	g.ChannelCount = values["channel"]
	g.CEPerChannel = values["ce"]
	g.PlanesPerDie = values["plane"]
	g.DiesPerCE = values["die/ce"]
	if len(conflicts) > 0 {
		g.Warning = "Conflicting or invalid geometry fields"
	}
	if v.Kind == "mask-inferred" {
		chs, ces := map[int]bool{}, map[int]bool{}
		for _, c := range v.Cells {
			chs[c.Channel] = true
			ces[c.CE] = true
		}
		if g.ChannelCount != 0 && g.ChannelCount != len(chs) || g.CEPerChannel != 0 && g.CEPerChannel != len(ces) {
			g.Warning = "Reported counts disagree with masks"
			g.ChannelCount = 0
			g.CEPerChannel = 0
		}
	}
	for _, b := range parseBanks(s) {
		if b.Description == "" {
			continue
		}
		if g.NAND == "" {
			g.NAND = b.Description
		} else if g.NAND != b.Description {
			g.NAND = "Mixed or inconsistent NAND descriptions"
		}
	}
	density := 0
	ambiguous := false
	for _, b := range parseBanks(s) {
		m := densityRE.FindStringSubmatch(b.Description)
		if m == nil {
			ambiguous = true
			continue
		}
		n, e := strconv.Atoi(m[1])
		if e != nil || n < 1 || n > 16384 {
			ambiguous = true
			continue
		}
		if density != 0 && density != n {
			ambiguous = true
		}
		density = n
	}
	if !ambiguous {
		g.DieGbit = density
	}
	for _, m := range pagesRE.FindAllStringSubmatch(s, -1) {
		if g.PagesPerBlock == "" {
			g.PagesPerBlock = m[1]
		} else if g.PagesPerBlock != m[1] {
			g.PagesPerBlock = "Conflicting"
		}
	}
	// Total geometry is an estimate only when the map supports a full Cartesian layout.
	if v.Kind == "mask-inferred" && g.ChannelCount > 0 && g.CEPerChannel > 0 && g.DiesPerCE > 0 && g.Warning == "" && len(v.Cells) == g.ChannelCount*g.CEPerChannel {
		g.TotalDies = g.ChannelCount * g.CEPerChannel * g.DiesPerCE
		g.TotalPlanes = g.TotalDies * g.PlanesPerDie
		if g.DieGbit > 0 && g.TotalDies*g.DieGbit%8 == 0 {
			g.RawGiB = g.TotalDies * g.DieGbit / 8
		}
	}
	return g
}
func geometryValue(n int) string {
	if n <= 0 {
		return "Unknown"
	}
	return fmt.Sprint(n)
}
func (g NANDGeometry) summary() string {
	return fmt.Sprintf("Reported geometry: CH %s | CE/CH %s | Die/CE %s | Planes/die %s\nEstimated totals: Dies %s | Planes %s | Raw GiB %s\nPhysical package count: not detectable from bank IDs\n", geometryValue(g.ChannelCount), geometryValue(g.CEPerChannel), geometryValue(g.DiesPerCE), geometryValue(g.PlanesPerDie), geometryValue(g.TotalDies), geometryValue(g.TotalPlanes), geometryValue(g.RawGiB))
}
