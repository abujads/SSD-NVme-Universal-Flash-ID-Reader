//go:build windows

package main

import "fmt"

const idMapMode = 112
const idMapPage = 113

var mapTitle, mapModeBox, mapPageBox, mapLegend uintptr
var mapGroups [4]uintptr
var mapLabels [4][4]uintptr
var mapControls []uintptr
var viewBase, viewShown MapView
var mapChoices []int
var viewPages [][2]int

func mapAdd(class, title string, x, y, w, h, id int, style uintptr) uintptr {
	hnd := add(class, title, x, y, w, h, id, style)
	mapControls = append(mapControls, hnd)
	call(u, "ShowWindow", hnd, 0)
	return hnd
}
func initMapPanel() {
	mapTitle = theme(mapAdd("STATIC", "Flash Map Information", 348, 249, 667, 23, 0, 0x80), uiAccent, uiWhite, sectionFont)
	mapModeBox = mapAdd("COMBOBOX", "", 348, 278, 393, 200, idMapMode, 0x210003)
	mapPageBox = mapAdd("COMBOBOX", "", 753, 278, 262, 200, idMapPage, 0x210003)
	for i := 0; i < 4; i++ {
		x := 348 + 169*i
		mapGroups[i] = theme(mapAdd("STATIC", "CHANNEL", x, 313, 160, 25, 0, 0x81), uiWhite, uiHeader, sectionFont)
		for j := 0; j < 4; j++ {
			h := mapAdd("STATIC", "", x, 343+63*j, 160, 58, 0, 0x81)
			mapLabels[i][j] = theme(h, uiMuted, uiNeutralBg, cellFont)
		}
	}
	mapLegend = theme(mapAdd("STATIC", "", 348, 601, 667, 30, 0, 0x80), uiMuted, uiWhite, smallFont)
}
func hideMapPanel() {
	for _, h := range mapControls {
		call(u, "ShowWindow", h, 0)
	}
	call(u, "ShowWindow", outputBox, 5)
}
func initView(v MapView, engine string) {
	viewBase = v
	mapChoices = []int{0}
	names := []string{"Strict / reported map"}
	selected := 0
	if v.canEstimate() {
		for _, ch := range []int{1, 2, 4, 8, 16, 32} {
			if v.estimate(ch).Kind != "bank-estimated" {
				continue
			}
			mapChoices = append(mapChoices, ch)
			names = append(names, fmt.Sprintf("Estimated bank order - assume %d CH", ch))
			if ch == 4 && (engine == "smi_flash_id_usb" || engine == "smi_flash_id_ata") {
				selected = len(names) - 1
			}
		}
	}
	combo(mapModeBox, names, selected)
	chooseMapMode()
}
func chooseMapMode() {
	viewShown = viewBase
	i := idx(mapModeBox)
	if i > 0 && i < len(mapChoices) {
		viewShown = viewBase.estimate(mapChoices[i])
	}
	viewPages = nil
	var names []string
	for ch := 0; ch < viewShown.Channels && len(viewShown.Cells) > 0; ch += 4 {
		for ce := 0; ce < viewShown.CEs; ce += 4 {
			viewPages = append(viewPages, [2]int{ch, ce})
			names = append(names, fmt.Sprintf("CH %d-%d  /  CE %d-%d", ch, min(ch+3, viewShown.Channels-1), ce, min(ce+3, viewShown.CEs-1)))
		}
	}
	if len(names) == 0 {
		names = []string{"No mapped coordinates"}
	}
	combo(mapPageBox, names, 0)
	if showingMap {
		renderMapPanel()
	}
}
func renderMapPanel() {
	resizeDashboard()
	for _, h := range mapControls {
		call(u, "ShowWindow", h, 5)
	}
	set(mapTitle, viewShown.title())
	i := idx(mapPageBox)
	if i < 0 || i >= len(viewPages) {
		for _, h := range mapGroups {
			call(u, "ShowWindow", h, 0)
		}
		for _, col := range mapLabels {
			for _, h := range col {
				call(u, "ShowWindow", h, 0)
			}
		}
		moveOutput(348, 313, 667, 280)
		call(u, "ShowWindow", outputBox, 5)
		textBox(outputBox, currentMap)
		set(mapLegend, "No physical coordinates. Select an estimated layout if offered, or view Full Report.")
		return
	}
	call(u, "ShowWindow", outputBox, 0)
	pg := viewPages[i]
	for x := 0; x < 4; x++ {
		ch := pg[0] + x
		if ch >= viewShown.Channels {
			call(u, "ShowWindow", mapGroups[x], 0)
		} else {
			set(mapGroups[x], fmt.Sprintf("CHANNEL %02d", ch))
		}
		for y := 0; y < 4; y++ {
			ce := pg[1] + y
			h := mapLabels[x][y]
			if ch >= viewShown.Channels || ce >= viewShown.CEs {
				call(u, "ShowWindow", h, 0)
				continue
			}
			c := viewShown.at(ch, ce)
			prefix := fmt.Sprintf("CE%d", ce)
			if c.Bank >= 0 {
				prefix += fmt.Sprintf(" B%02d", c.Bank)
			}
			state := c.State
			fg, bg := uiMuted, uiNeutralBg
			switch state {
			case "ID":
				if viewShown.Kind == "bank-estimated" {
					state = "EST"
					fg, bg = uiAmberInk, uiAmberBg
				} else {
					fg, bg = uiGreenInk, uiGreenBg
				}
			case "inferred":
				state = "INFERRED"
				fg, bg = uiAmberInk, uiAmberBg
			case "unreported":
				state = "?"
			case "zero", "FF":
			default:
				fg, bg = uiRedInk, uiRedBg
			}
			theme(h, fg, bg, cellFont)
			set(h, prefix+"  /  "+state+"\r\n"+splitMapID(c.ID))
			call(u, "InvalidateRect", h, 0, 1)
		}
	}
	set(mapLegend, "Green: plausible ID  |  Amber: estimated / inferred  |  Gray: unknown / zero / FF  |  Red: conflict")
}
func showMap(on bool) {
	showingMap = on
	if on {
		set(mapBtn, "Full Report")
		renderMapPanel()
	} else {
		hideMapPanel()
		moveOutput(348, 248, 667, 382)
		send(outputBox, 0x30, monoFont, 1)
		textBox(outputBox, currentReport)
		set(mapBtn, "CH / CE Map")
	}
}
