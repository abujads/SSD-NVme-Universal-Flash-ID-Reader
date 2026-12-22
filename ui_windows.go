//go:build windows

package main

import (
	"fmt"
	"strings"
	"unsafe"
)

// A restrained native Win32 light theme. Buttons retain their standard keyboard
// and accessibility semantics; only their drawing is customized.
const (
	uiBG        uintptr = 0x00F4F0EC // COLORREF is BGR
	uiWhite     uintptr = 0x00FFFFFF
	uiInk       uintptr = 0x00342B21
	uiMuted     uintptr = 0x00746558
	uiHeader    uintptr = 0x00372A1C
	uiAccent    uintptr = 0x007C6D0D
	uiBorder    uintptr = 0x00E4DCD3
	uiGreenBg   uintptr = 0x00EDF5E2
	uiGreenInk  uintptr = 0x004D6820
	uiAmberBg   uintptr = 0x00DEF3FF
	uiAmberInk  uintptr = 0x00236C8A
	uiRedBg     uintptr = 0x00E9E5FF
	uiRedInk    uintptr = 0x003538AB
	uiNeutralBg uintptr = 0x00F1EEEA
	uiNav       uintptr = 0x003C3024
	uiNavMuted  uintptr = 0x00CCBDAA
	uiNavButton uintptr = 0x004C3D2E
)

type uiRect struct{ Left, Top, Right, Bottom int32 }
type uiPaint struct {
	DC              uintptr
	Erase           int32
	Rect            uiRect
	Restore, Update int32
	Reserved        [32]byte
}
type uiDraw struct {
	Type, ID, ItemID, Action, State uint32
	Hwnd, DC                        uintptr
	Rect                            uiRect
	Data                            uintptr
}
type uiStyle struct{ fg, bg uintptr }

var uiStyles = map[uintptr]uiStyle{}
var uiBrushes = map[uintptr]uintptr{}
var titleFont, sectionFont, smallFont, cellFont uintptr
var geometryDetail, geometryNAND, resultHeading, metricFont uintptr

func brush(c uintptr) uintptr {
	if b := uiBrushes[c]; b != 0 {
		return b
	}
	b := call(g, "CreateSolidBrush", c)
	uiBrushes[c] = b
	return b
}
func fill(dc uintptr, r uiRect, c uintptr) {
	call(u, "FillRect", dc, uintptr(unsafe.Pointer(&r)), brush(c))
}
func makeFont(size, weight int, face string) uintptr {
	return call(g, "CreateFontW", uintptr(-size), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, ptr(face))
}
func theme(h, fg, bg, f uintptr) uintptr {
	uiStyles[h] = uiStyle{fg, bg}
	if f != 0 {
		send(h, 0x30, f, 1)
	}
	return h
}
func uiLabel(s string, x, y, w, h int, fg, bg, f uintptr) uintptr {
	return theme(add("STATIC", s, x, y, w, h, 0, 0x80), fg, bg, f)
}
func uiButton(s string, x, y, w, h, id int) uintptr {
	return add("BUTTON", s, x, y, w, h, id, 0x10000|0xB)
}
func themeStatic(dc, h uintptr) uintptr {
	if st, ok := uiStyles[h]; ok {
		call(g, "SetTextColor", dc, st.fg)
		call(g, "SetBkColor", dc, st.bg)
		call(g, "SetBkMode", dc, 2)
		return brush(st.bg)
	}
	if h == outputBox {
		call(g, "SetTextColor", dc, uiInk)
		call(g, "SetBkColor", dc, uiWhite)
		return brush(uiWhite)
	}
	call(g, "SetTextColor", dc, uiInk)
	call(g, "SetBkColor", dc, uiWhite)
	return brush(uiWhite)
}
func paintDashboard(h uintptr) {
	var p uiPaint
	dc := call(u, "BeginPaint", h, uintptr(unsafe.Pointer(&p)))
	if dc == 0 {
		return
	}
	var client uiRect
	call(u, "GetClientRect", h, uintptr(unsafe.Pointer(&client)))
	fill(dc, client, uiBG)
	d := dashboard
	if !layoutReady {
		d = computeDashboard(int(client.Right), int(client.Bottom), 4, 4)
	}
	toRect := func(r layoutRect) uiRect { return uiRect{int32(r.X), int32(r.Y), int32(r.right()), int32(r.bottom())} }
	fill(dc, toRect(d.Header), uiHeader)
	fill(dc, toRect(d.Nav), uiNav)
	for _, item := range []layoutRect{d.Setup, d.Result, d.Footer} {
		r := toRect(item)
		fill(dc, r, uiBorder)
		r.Left++
		r.Top++
		r.Right--
		r.Bottom--
		fill(dc, r, uiWhite)
	}
	r := toRect(d.Result)
	r.Bottom = r.Top + 3
	fill(dc, r, uiAccent)
	call(u, "EndPaint", h, uintptr(unsafe.Pointer(&p)))
}
func drawButton(l uintptr) bool {
	if l == 0 {
		return false
	}
	d := (*uiDraw)(unsafe.Pointer(l))
	if d.Type != 4 {
		return false
	}
	fg, bg := uiInk, uiNeutralBg
	nav := d.ID >= idNavBase && int(d.ID) < idNavBase+len(navNames)
	if nav {
		fg, bg = uiWhite, uiNavButton
	}
	if d.ID == idFullscreen {
		fg, bg = uiWhite, uiNavButton
	}
	if d.ID == idRead || d.ID == idTraining || d.ID == idLabAction || int(d.ID) == idNavBase+activePage {
		fg, bg = uiWhite, uiAccent
	}
	if d.State&4 != 0 {
		fg, bg = uiMuted, uiNeutralBg
		if nav {
			fg, bg = uiNavMuted, uiNav
		}
	} else if d.State&1 != 0 {
		fg, bg = uiWhite, uiHeader
	}
	fill(d.DC, d.Rect, bg)
	var buf [256]uint16
	call(u, "GetWindowTextW", d.Hwnd, uintptr(unsafe.Pointer(&buf[0])), 256)
	call(g, "SetBkMode", d.DC, 1)
	call(g, "SetTextColor", d.DC, fg)
	old := call(g, "SelectObject", d.DC, sectionFont)
	r := d.Rect
	flags := uintptr(0x25 | 0x800 | 0x8000)
	if nav {
		r.Left += 10
		r.Right -= 5
		flags = 0x24 | 0x800 | 0x8000
	}
	if d.ID == idLabAction || d.ID == idLabSecondary || d.ID == idLabOpen {
		call(g, "SelectObject", d.DC, smallFont)
		r.Left += 4
		r.Right -= 4
		measure := r
		call(u, "DrawTextW", d.DC, uintptr(unsafe.Pointer(&buf[0])), ^uintptr(0), uintptr(unsafe.Pointer(&measure)), 0x411|0x800)
		r.Top += max(int32(0), (r.Bottom-r.Top-(measure.Bottom-measure.Top))/2)
		flags = 0x11 | 0x800
	}
	call(u, "DrawTextW", d.DC, uintptr(unsafe.Pointer(&buf[0])), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags)
	if old != 0 {
		call(g, "SelectObject", d.DC, old)
	}
	if d.State&16 != 0 {
		r.Left += 3
		r.Top += 3
		r.Right -= 3
		r.Bottom -= 3
		call(u, "DrawFocusRect", d.DC, uintptr(unsafe.Pointer(&r)))
	}
	return true
}
func resetGeometry() {
	if metricValues[0] == 0 {
		return
	}
	for _, h := range metricValues {
		set(h, "--")
	}
	set(geometryDetail, "Run Flash ID to view NAND geometry and estimated raw capacity.")
	set(geometryNAND, "NAND identification not yet available")
}
func showGeometry(v MapView) {
	gg := v.Geometry
	for i, val := range []int{gg.ChannelCount, gg.CEPerChannel, gg.DiesPerCE, gg.PlanesPerDie} {
		set(metricValues[i], geometryValue(val))
	}
	line := fmt.Sprintf("Estimated: %s dies  |  %s planes  |  %s GiB raw", geometryValue(gg.TotalDies), geometryValue(gg.TotalPlanes), geometryValue(gg.RawGiB))
	if gg.PagesPerBlock != "" {
		line += "  |  Pages/block: " + gg.PagesPerBlock
	}
	if gg.Warning != "" {
		line = gg.Warning + " - totals withheld"
	}
	if v.Candidate {
		line = "Candidate | " + line
	}
	set(geometryDetail, line)
	nand := gg.NAND
	if nand == "" {
		nand = "NAND description not reported"
	}
	set(geometryNAND, nand)
}
func splitMapID(id string) string {
	fields := strings.Fields(id)
	if len(fields) == 0 {
		return "Not reported"
	}
	if len(fields) > 8 {
		return strings.Join(fields[:4], " ") + "\r\n" + strings.Join(fields[4:8], " ") + " ..."
	}
	if len(fields) > 4 {
		return strings.Join(fields[:4], " ") + "\r\n" + strings.Join(fields[4:], " ")
	}
	return id
}
