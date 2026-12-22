//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"
)

const navOffset = 166
const idNavBase = 200
const idLabAction = 220
const idLabSecondary = 221
const idLabOpen = 222

var navNames = []string{"Drive information", "Flash ID Reader", "CH / CE Map", "NAND Database", "SMART / Health", "Geometry Calculator", "Sector Viewer", "Drive Diagnostics", "Reports"}
var navButtons []uintptr
var labControls []uintptr
var labTitle, labHint, labInput, labAction, labSecondary, labOpen, labOutput uintptr
var activePage = 1
var latestDiagDir, latestDiagText string
var labReports []string
var archiveReference []NANDEntry
var referenceLoaded bool

func showControl(h uintptr, b bool) {
	if b {
		call(u, "ShowWindow", h, 5)
	} else {
		call(u, "ShowWindow", h, 0)
	}
}
func readText(h uintptr) string {
	n := int(call(u, "GetWindowTextLengthW", h))
	if n > 4096 {
		n = 4096
	}
	a := make([]uint16, n+1)
	call(u, "GetWindowTextW", h, uintptr(unsafe.Pointer(&a[0])), uintptr(len(a)))
	return strings.TrimSpace(stringFromUTF16(a))
}
func stringFromUTF16(a []uint16) string {
	var b strings.Builder
	for _, v := range a {
		if v == 0 {
			break
		}
		b.WriteRune(rune(v))
	}
	return b.String()
}
func initLab() {
	navTitle = uiLabel("WORKSPACE", -145, 89, 138, 22, uiNavMuted, uiNav, sectionFont)
	for i, n := range navNames {
		navButtons = append(navButtons, uiButton(n, -145, 124+48*i, 142, 39, idNavBase+i))
	}
	navBottom = uiLabel("LOCAL / NO TELEMETRY", -145, 600, 142, 30, uiNavMuted, uiNav, smallFont)
	labTitle = uiLabel("", 348, 89, 667, 28, uiAccent, uiWhite, titleFont)
	labHint = uiLabel("", 348, 127, 667, 62, uiMuted, uiWhite, font)
	labInput = theme(add("EDIT", "", 348, 199, 667, 29, 0, 0x10000|0x800000|0x80), uiInk, uiWhite, font)
	labAction = uiButton("", 348, 240, 216, 34, idLabAction)
	labSecondary = uiButton("", 575, 240, 220, 34, idLabSecondary)
	labOpen = uiButton("Open output folder", 806, 240, 209, 34, idLabOpen)
	labOutput = theme(add("EDIT", "", 348, 286, 667, 344, 0, 0x00b008c4|0x00010000), uiInk, uiWhite, monoFont)
	send(labOutput, 0xc5, 0x7ffffffe, 0)
	labControls = []uintptr{labTitle, labHint, labInput, labAction, labSecondary, labOpen, labOutput}
	for _, h := range labControls {
		showControl(h, false)
	}
}
func flashControls() []uintptr {
	a := []uintptr{resultHeading, openBtn, geometryNAND, geometryDetail, mapBtn, statusBox, outputBox}
	for i := range metricLabels {
		a = append(a, metricLabels[i], metricValues[i])
	}
	return a
}
func moveOutput(x, y, w, h int) {
	resizeOutput()
}
func selectPage(p int) {
	if busy || p < 0 || p >= len(navNames) {
		return
	}
	activePage = p
	for _, h := range navButtons {
		call(u, "InvalidateRect", h, 0, 1)
	}
	for _, h := range labControls {
		showControl(h, false)
	}
	hideMapPanel()
	showingMap = false
	for _, h := range flashControls() {
		showControl(h, p == 1 || p == 2)
	}
	if p == 1 || p == 2 {
		moveOutput(348, 248, 667, 382)
		set(mapBtn, "CH / CE Map")
		textBox(outputBox, currentReport)
		if p == 2 && currentMap != "" && viewBase.Kind != "" {
			showMap(true)
		} else if p == 2 {
			textBox(outputBox, "Run Read Flash ID to populate the channel/CE map.")
		}
		return
	}
	for _, h := range labControls {
		showControl(h, true)
	}
	set(labTitle, navNames[p])
	set(labInput, "")
	set(labOutput, "")
	showControl(labInput, false)
	showControl(labSecondary, false)
	enable(labOpen, latestDiagDir != "" || latestDir != "")
	switch p {
	case 0:
		set(labHint, "Windows disk identity, controller hints and bridge observations. Native Identify is opt-in.")
		set(labAction, "Read ATA / NVMe Identify")
		showControl(labSecondary, true)
		set(labSecondary, "Refresh displayed info")
		textBox(labOutput, driveInfo())
	case 3:
		set(labHint, "Search the local NAND reference by full/partial hex ID or description. Save observations from the current successful Flash ID report.")
		showControl(labInput, true)
		set(labAction, "Search NAND database")
		showControl(labSecondary, true)
		set(labSecondary, "Save current NAND IDs")
		textBox(labOutput, searchNAND(loadNAND(), ""))
	case 4:
		set(labHint, "Read standard NVMe SMART/Health (native NVMe) and Windows reliability counters. Blank or unsupported fields remain unknown.")
		set(labAction, "Read SMART / health")
		textBox(labOutput, "Click to read. No background polling.")
	case 5:
		set(labHint, "Enter channels, CE/channel, dies/CE, planes/die, Gbit/die (comma separated). Calculations assume a complete topology.")
		showControl(labInput, true)
		set(labAction, "Calculate geometry")
		showControl(labSecondary, true)
		set(labSecondary, "Use reported geometry")
		g := viewBase.Geometry
		if g.ChannelCount > 0 && g.CEPerChannel > 0 && g.DiesPerCE > 0 && g.PlanesPerDie > 0 && g.DieGbit > 0 {
			set(labInput, fmt.Sprintf("%d,%d,%d,%d,%d", g.ChannelCount, g.CEPerChannel, g.DiesPerCE, g.PlanesPerDie, g.DieGbit))
		}
		textBox(labOutput, "Manual geometry only. Planes are not additional dies or CE signals.")
	case 6:
		set(labHint, "Enter one logical block address (decimal). Reads exactly one reported logical sector and saves its binary/hex data locally.")
		showControl(labInput, true)
		set(labInput, "0")
		set(labAction, "Read one sector")
		textBox(labOutput, "No writes. Do not use on critical or unstable devices without assessing the risk.")
	case 7:
		set(labHint, "Enter starting LBA. Optional bounded sample: up to four consecutive sectors, no retries; stops after error or slow response.")
		showControl(labInput, true)
		set(labInput, "0")
		set(labAction, "Run read sample")
		textBox(labOutput, "Not a full surface scan, benchmark or recovery operation. Driver timeouts may still be lengthy.")
	case 8:
		set(labHint, "Current target session reports. Results are saved locally, including raw binary data where available. Never publish customer data.")
		set(labAction, "Refresh report list")
		showControl(labSecondary, true)
		set(labSecondary, "Export text summary")
		textBox(labOutput, reportList())
	}
}
func driveInfo() string {
	d, ok := selectedDrive()
	if !ok {
		return "Select a physical drive from Device Setup."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "WINDOWS DEVICE INFORMATION\n\nDisk: %d\nModel: %s\nBus: %s\nSerial: %s\nFirmware: %s\nSize: %d bytes\nLogical sector: %d bytes (0 = unknown)\nMounted: %s\nBoot/system: %t/%t\nProtection metadata verified: %t\n\n", d.Number, d.Model, d.Bus, d.Serial, d.Firmware, d.Size, d.LogicalSector, d.Mounted, d.Boot, d.System, d.Verified)
	if d.Bus == "USB" {
		b.WriteString("USB bridge: see backend report; Windows model alone is not proof of bridge chip or underlying protocol.\n")
	}
	if d.Size > 0 && d.Size <= 2*1024*1024*1024 {
		b.WriteString("Small capacity: possible ROM/loader signature only, not proof.\n")
	}
	b.WriteString("Controller model hints (not verified):\n")
	for _, e := range all {
		if recommend(e, d) {
			fmt.Fprintln(&b, e.Title)
		}
	}
	if currentReport != "" {
		_, raw, ok := strings.Cut(currentReport, "\nRAW BACKEND OUTPUT\n")
		if ok && !strings.Contains(currentReport, "DRIVE MISMATCH") {
			b.WriteString("\nBACKEND REPORTED FIELDS\n")
			seen := map[string]bool{}
			for _, m := range modelRE.FindAllStringSubmatch(raw, -1) {
				s := m[1] + ": " + m[2]
				if !seen[s] {
					fmt.Fprintln(&b, s)
					seen[s] = true
				}
			}
		}
	}
	return b.String()
}
func dataRoot() (string, error) {
	p, e := os.UserCacheDir()
	if e != nil {
		return "", e
	}
	p = filepath.Join(p, "Intersoft", "FlashID")
	return p, os.MkdirAll(p, 0700)
}
func storedNAND() []NANDEntry {
	p, e := dataRoot()
	if e != nil {
		return nil
	}
	f := filepath.Join(p, "NAND-observations.json")
	if info, e := os.Stat(f); e == nil && info.Size() <= 4*1024*1024 {
		if raw, e := os.ReadFile(f); e == nil {
			var stored []NANDEntry
			if json.Unmarshal(raw, &stored) == nil {
				return stored
			}
		}
	}
	return nil
}
func loadNAND() []NANDEntry {
	if !referenceLoaded {
		archiveReference = archiveNAND(archive)
		referenceLoaded = true
	}
	a := append([]NANDEntry(nil), starterNAND...)
	a = append(a, archiveReference...)
	a = append(a, storedNAND()...)
	var out []NANDEntry
	seen := map[string]bool{}
	for _, v := range a {
		k := v.ID + "|" + v.Description
		if !seen[k] {
			seen[k] = true
			out = append(out, v)
		}
	}
	return out
}
func saveNAND() string {
	obs := observedNAND(currentReport)
	if len(obs) == 0 {
		return "No confirmed-target successful Flash ID observations with descriptions to save."
	}
	p, e := dataRoot()
	if e != nil {
		return e.Error()
	}
	all := loadNAND()
	stored := storedNAND()
	seen := map[string]bool{}
	for _, x := range all {
		seen[x.ID+"|"+x.Description] = true
	}
	n := 0
	for _, x := range obs {
		if !seen[x.ID+"|"+x.Description] {
			all = append(all, x)
			stored = append(stored, x)
			seen[x.ID+"|"+x.Description] = true
			n++
		}
	}
	b, e := json.MarshalIndent(stored, "", "  ")
	if e != nil {
		return e.Error()
	}
	if len(b) > 4*1024*1024 {
		return "Local database size limit reached"
	}
	if e = os.WriteFile(filepath.Join(p, "NAND-observations.json"), b, 0600); e != nil {
		return e.Error()
	}
	return fmt.Sprintf("Saved %d new observation(s).\n\n", n) + searchNAND(all, "")
}
func reportList() string {
	var b strings.Builder
	b.WriteString("CURRENT TARGET LOCAL REPORTS\n\n")
	for _, p := range append([]string{latestDir}, labReports...) {
		if p == "" {
			continue
		}
		fmt.Fprintln(&b, p)
		a, e := os.ReadDir(p)
		if e != nil {
			fmt.Fprintln(&b, e)
			continue
		}
		for _, v := range a {
			if !v.IsDir() && (strings.HasSuffix(v.Name(), ".txt") || strings.HasSuffix(v.Name(), ".json") || strings.HasSuffix(v.Name(), ".bin")) {
				fmt.Fprintln(&b, "  "+v.Name())
			}
		}
	}
	if latestDir == "" && len(labReports) == 0 {
		b.WriteString("No reports for current selection.\n")
	}
	return b.String()
}
func saveDiagnostic(d Drive, name string, r diagResult) (string, string) {
	p, e := dataRoot()
	if e != nil {
		return r.Text + "\nSave failed: " + e.Error(), ""
	}
	p = filepath.Join(p, "Diagnostics")
	if e = os.MkdirAll(p, 0700); e != nil {
		return r.Text + "\nSave failed: " + e.Error(), ""
	}
	p, e = os.MkdirTemp(p, "session-")
	if e != nil {
		return r.Text + "\nSave failed: " + e.Error(), ""
	}
	out := fmt.Sprintf("Target: %s\nOperation: %s\n\n%s", d.label(), name, r.Text)
	for n, b := range r.Blobs {
		if e = os.WriteFile(filepath.Join(p, filepath.Base(n)), b, 0600); e != nil {
			out += "\nBinary save failed: " + e.Error()
		}
	}
	if e = os.WriteFile(filepath.Join(p, "Diagnostic-report.txt"), []byte(out), 0600); e != nil {
		out += "\nReport save failed: " + e.Error()
	}
	return out, p
}
func labClick(secondary bool) {
	if busy {
		return
	}
	p := activePage
	switch p {
	case 3:
		if secondary {
			textBox(labOutput, saveNAND())
		} else {
			textBox(labOutput, searchNAND(loadNAND(), readText(labInput)))
		}
		return
	case 5:
		if secondary {
			g := viewBase.Geometry
			if g.ChannelCount <= 0 || g.CEPerChannel <= 0 || g.DiesPerCE <= 0 || g.PlanesPerDie <= 0 || g.DieGbit <= 0 {
				textBox(labOutput, "Complete reported geometry unavailable.")
				return
			}
			set(labInput, fmt.Sprintf("%d,%d,%d,%d,%d", g.ChannelCount, g.CEPerChannel, g.DiesPerCE, g.PlanesPerDie, g.DieGbit))
		}
		s, e := calculateGeometry(readText(labInput))
		if e != nil {
			s = e.Error()
		}
		textBox(labOutput, s)
		return
	case 8:
		if secondary {
			d, ok := selectedDrive()
			if !ok {
				return
			}
			if currentReport == "" && latestDiagText == "" {
				textBox(labOutput, "No report to export.")
				return
			}
			s, dir := saveDiagnostic(d, "Combined text export", diagResult{Text: currentReport + "\n\nLATEST DIAGNOSTIC\n" + latestDiagText})
			if dir != "" {
				latestDiagDir = dir
				labReports = append(labReports, dir)
				enable(labOpen, true)
			}
			textBox(labOutput, "Export result:\n"+dir+"\n"+s)
		} else {
			textBox(labOutput, reportList())
		}
		return
	case 0:
		if secondary {
			textBox(labOutput, driveInfo())
			return
		}
	}
	d, ok := selectedDrive()
	if !ok || !d.Verified || d.Boot || d.System {
		msg("Select an unprotected, verified target disk.", 0x30)
		return
	}
	var lba uint64
	if p == 6 || p == 7 {
		v, e := strconv.ParseUint(readText(labInput), 10, 64)
		if e != nil {
			msg("Enter a decimal LBA.", 0x30)
			return
		}
		lba = v
		if _, e = sectorOffset(lba, d.Size, d.LogicalSector); e != nil {
			msg(e.Error(), 0x30)
			return
		}
	}
	warning := "This opt-in operation sends only standard read/query commands, but any read may stress failing drives. Do not disconnect the target during operation. Local diagnostic results may contain sensitive data.\r\n\r\n" + d.label()
	if msg(warning, 0x34|0x100) != 6 {
		return
	}
	setBusy(true)
	textBox(labOutput, "Running selected diagnostic. Driver timeouts may take time.")
	go func() {
		var r diagResult
		switch p {
		case 0:
			r = identifyDiagnostic(d)
		case 4:
			r = healthDiagnostic(d)
		case 6:
			r = sectorDiagnostic(d, lba)
		case 7:
			r = stabilityDiagnostic(d, lba)
		default:
			r.Text = "Unknown operation"
		}
		out, dir := saveDiagnostic(d, navNames[p], r)
		post(func() {
			latestDiagText = out
			latestDiagDir = dir
			if dir != "" {
				labReports = append(labReports, dir)
			}
			setBusy(false)
			textBox(labOutput, out)
			enable(labOpen, dir != "" || latestDir != "")
		})
	}()
}
func clearLabTarget() {
	latestDiagDir, latestDiagText = "", ""
	labReports = nil
	latestDir = ""
	if activePage != 1 && activePage != 2 && labOutput != 0 {
		textBox(labOutput, "Target selection changed. Refresh this page before running a diagnostic.")
		enable(labOpen, false)
	}
}
