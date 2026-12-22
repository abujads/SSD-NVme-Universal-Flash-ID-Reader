//go:build windows

package main

import "unsafe"

const idFullscreen = 114

var headerTitle, headerSub, versionLabel, fullscreenBtn, navTitle, navBottom, setupTitle uintptr
var driveLabel, busLabel, modeLabel, engineLabel, gdpLabel, trainingTitle, trainingButton uintptr
var metricLabels, metricValues [4]uintptr
var dashboard dashboardLayout
var layoutReady, fullScreen bool
var savedStyle uintptr
var savedPlacement windowPlacement

type windowPlacement struct {
	Length, Flags, ShowCmd uint32
	MinX, MinY, MaxX, MaxY int32
	Normal                 uiRect
}
type monitorInfo struct {
	Size          uint32
	Monitor, Work uiRect
	Flags         uint32
}
type minMaxInfo struct{ Reserved, MaxSize, MaxPosition, MinTrackSize, MaxTrackSize struct{ X, Y int32 } }

func place(h uintptr, r layoutRect) {
	if h == 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	call(u, "MoveWindow", h, uintptr(r.X), uintptr(r.Y), uintptr(r.W), uintptr(r.H), 0)
}
func currentMapExtent() (int, int) {
	i := idx(mapPageBox)
	if i >= 0 && i < len(viewPages) {
		pg := viewPages[i]
		return bounded(viewShown.Channels-pg[0], 1, 4), bounded(viewShown.CEs-pg[1], 1, 4)
	}
	return 4, 4
}
func resizeDashboard() {
	if !layoutReady || hwnd == 0 {
		return
	}
	var r uiRect
	if call(u, "GetClientRect", hwnd, uintptr(unsafe.Pointer(&r))) == 0 || r.Right <= 0 || r.Bottom <= 0 {
		return
	}
	c, rows := currentMapExtent()
	dashboard = computeDashboard(int(r.Right), int(r.Bottom), c, rows)
	d := dashboard
	for _, item := range []struct {
		h uintptr
		r layoutRect
	}{
		{headerTitle, d.HeaderTitle}, {headerSub, d.HeaderSub}, {versionLabel, d.Version}, {fullscreenBtn, d.Fullscreen},
		{navTitle, d.NavTitle}, {navBottom, d.NavBottom}, {setupTitle, d.SetupTitle}, {driveLabel, d.DriveLabel}, {driveBox, d.Drive}, {scanBtn, d.Scan},
		{busLabel, d.BusLabel}, {busBox, d.Bus}, {modeLabel, d.ModeLabel}, {modeBox, d.Mode}, {engineLabel, d.EngineLabel}, {engineBox, d.Engine}, {gdpLabel, d.GDPLabel}, {gdpBox, d.GDP}, {forceBox, d.Force}, {noteBox, d.Note}, {readBtn, d.Read},
		{resultHeading, d.ResultTitle}, {openBtn, d.Open}, {geometryNAND, d.NAND}, {geometryDetail, d.GeometryDetail}, {mapBtn, d.MapButton}, {statusBox, d.Status},
		{mapTitle, d.MapTitle}, {mapModeBox, d.MapMode}, {mapPageBox, d.MapPage}, {mapLegend, d.MapLegend},
		{labTitle, d.LabTitle}, {labHint, d.LabHint}, {labInput, d.LabInput}, {labAction, d.LabAction}, {labSecondary, d.LabSecondary}, {labOpen, d.LabOpen}, {labOutput, d.LabOutput},
		{trainingTitle, d.TrainingTitle}, {trainingNote, d.TrainingHint}, {trainingButton, d.TrainingButton},
	} {
		place(item.h, item.r)
	}
	for i, h := range navButtons {
		place(h, d.NavButtons[i])
	}
	for i := 0; i < 4; i++ {
		place(metricLabels[i], d.MetricLabels[i])
		place(metricValues[i], d.MetricValues[i])
		place(mapGroups[i], d.MapHeaders[i])
		for j := 0; j < 4; j++ {
			place(mapLabels[i][j], d.MapCells[i][j])
		}
	}
	resizeOutput()
	// Redraw children once after moving controls. No report parsing or disk IO here.
	call(u, "RedrawWindow", hwnd, 0, 0, 0x0001|0x0080|0x0004)
}
func resizeOutput() {
	if !layoutReady {
		return
	}
	if showingMap && len(viewPages) == 0 {
		place(outputBox, dashboard.MapFallback)
	} else {
		place(outputBox, dashboard.Report)
	}
	call(u, "InvalidateRect", outputBox, 0, 1)
}
func applyMinTrack(l uintptr) {
	if l == 0 || fullScreen {
		return
	}
	r := uiRect{0, 0, minClientWidth, minClientHeight}
	style := call(u, "GetWindowLongPtrW", hwnd, uintptr(^uintptr(15))) // GWL_STYLE = -16
	if hwnd == 0 {
		style = 0x02CF0000
	}
	call(u, "AdjustWindowRectEx", uintptr(unsafe.Pointer(&r)), style, 0, 0)
	p := (*minMaxInfo)(unsafe.Pointer(l))
	p.MinTrackSize.X = r.Right - r.Left
	p.MinTrackSize.Y = r.Bottom - r.Top
}
func toggleFullscreen() {
	if hwnd == 0 {
		return
	}
	const styleIndex = ^uintptr(15) // -16
	const frameChanged = 0x0020
	if !fullScreen {
		savedPlacement = windowPlacement{Length: uint32(unsafe.Sizeof(windowPlacement{}))}
		if call(u, "GetWindowPlacement", hwnd, uintptr(unsafe.Pointer(&savedPlacement))) == 0 {
			return
		}
		savedStyle = call(u, "GetWindowLongPtrW", hwnd, styleIndex)
		mon := call(u, "MonitorFromWindow", hwnd, 2)
		info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
		if call(u, "GetMonitorInfoW", mon, uintptr(unsafe.Pointer(&info))) == 0 {
			return
		}
		fullScreen = true
		call(u, "ShowWindow", hwnd, 9) // restore before removing frame
		call(u, "SetWindowLongPtrW", hwnd, styleIndex, (savedStyle&^uintptr(0x21CF0000))|0x80000000)
		r := info.Monitor
		call(u, "SetWindowPos", hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), frameChanged|0x0004|0x0010)
		set(fullscreenBtn, "Exit full screen")
	} else {
		fullScreen = false
		call(u, "SetWindowLongPtrW", hwnd, styleIndex, savedStyle&^uintptr(0x21000000))
		call(u, "SetWindowPlacement", hwnd, uintptr(unsafe.Pointer(&savedPlacement)))
		call(u, "SetWindowPos", hwnd, 0, 0, 0, 0, 0, frameChanged|0x0001|0x0002|0x0004|0x0010)
		set(fullscreenBtn, "Full screen  F11")
	}
	resizeDashboard()
}
