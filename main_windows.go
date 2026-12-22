//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")
var k = syscall.NewLazyDLL("kernel32.dll")
var g = syscall.NewLazyDLL("gdi32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")

func call(d *syscall.LazyDLL, n string, args ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(args...)
	return r
}

// Keep UTF-16 backing arrays alive through synchronous Win32 calls on the UI thread.
var stringRefs [32]*uint16
var stringRefIndex int

func ptr(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", "?"))
	stringRefs[stringRefIndex%len(stringRefs)] = p
	stringRefIndex++
	return uintptr(unsafe.Pointer(p))
}
func send(h uintptr, m uint32, w, l uintptr) uintptr {
	return call(u, "SendMessageW", h, uintptr(m), w, l)
}
func set(h uintptr, s string) { call(u, "SetWindowTextW", h, ptr(s)) }
func msg(s string, flags uintptr) uintptr {
	return call(u, "MessageBoxW", hwnd, ptr(s), ptr("Intersoft Universal Flash ID"), flags)
}
func combo(h uintptr, items []string, sel int) {
	send(h, 0x14b, 0, 0)
	for _, s := range items {
		send(h, 0x143, 0, ptr(s))
	}
	if sel >= 0 {
		send(h, 0x14e, uintptr(sel), 0)
	}
}
func idx(h uintptr) int { return int(int32(send(h, 0x147, 0, 0))) }
func selectedDrive() (Drive, bool) {
	i := idx(driveBox)
	if i < 0 || i >= len(drives) {
		return Drive{}, false
	}
	return drives[i], true
}
func enable(h uintptr, b bool) {
	v := uintptr(0)
	if b {
		v = 1
	}
	call(u, "EnableWindow", h, v)
}
func textBox(h uintptr, s string) {
	if len(s) > 250000 {
		s = s[:250000] + "\n[Display truncated; full unified report is in the session folder.]"
	}
	set(h, strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n"))
}

const WM_APP = 0x8000
const (
	idScan     = 101
	idDrive    = 102
	idBus      = 103
	idMode     = 104
	idEngine   = 105
	idGDP      = 106
	idRead     = 107
	idOpen     = 108
	idForce    = 109
	idMap      = 110
	idTraining = 111
)

var hwnd, driveBox, busBox, modeBox, engineBox, gdpBox, forceBox, noteBox, outputBox, statusBox, scanBtn, readBtn, openBtn uintptr
var instance, font, mapBtn, monoFont, trainingNote uintptr
var currentReport, currentMap string
var showingMap bool
var drives []Drive
var candidates []Engine
var all = catalog()
var busy bool
var latestDir string
var archive string
var events = make(chan func(), 8)
var buses = []string{"Select protocol", "SATA", "NVMe", "SD"}
var modes = []string{"Normal / unknown", "ROM mode (operator selected)", "Loader / GDP mode (operator selected)"}
var gdps = []string{"Select exact GDP", "GDP605.bin", "GDP606.bin", "GDP608.bin", "GDP616.bin", "GDP661.bin", "GDP662.bin", "GDP667.bin", "GDP670.bin", "GDP8115.bin", "GDP8215.bin"}

func post(f func()) { events <- f; call(u, "PostMessageW", hwnd, WM_APP, 0, 0) }
func setBusy(b bool) {
	busy = b
	for _, h := range []uintptr{driveBox, busBox, modeBox, engineBox, gdpBox, forceBox, scanBtn, readBtn} {
		enable(h, !b)
	}
	enable(openBtn, !b && latestDir != "")
	enable(mapBtn, !b && currentMap != "")
	for _, h := range navButtons {
		enable(h, !b)
	}
	for _, h := range []uintptr{labAction, labSecondary, labInput, labOpen} {
		if h != 0 {
			enable(h, !b)
		}
	}
	if labOpen != 0 {
		enable(labOpen, !b && (latestDiagDir != "" || latestDir != ""))
	}
}
func add(class, title string, x, y, w, h, id int, style uintptr) uintptr {
	r := call(u, "CreateWindowExW", 0, ptr(class), ptr(title), style|0x50000000, uintptr(x+navOffset), uintptr(y), uintptr(w), uintptr(h), hwnd, uintptr(id), instance, 0)
	send(r, 0x30, font, 1)
	return r
}
func label(s string, x, y, w int) { uiLabel(s, x, y, w, 22, uiMuted, uiWhite, smallFont) }
func layout() {
	font = makeFont(15, 400, "Segoe UI")
	titleFont = makeFont(25, 600, "Segoe UI")
	sectionFont = makeFont(15, 600, "Segoe UI")
	smallFont = makeFont(13, 400, "Segoe UI")
	monoFont = makeFont(14, 400, "Consolas")
	cellFont = makeFont(12, 400, "Consolas")
	metricFont = makeFont(23, 600, "Segoe UI")
	headerTitle = uiLabel("INTERSOFT  /  FLASH ID LAB", 22, 9, 650, 32, uiWhite, uiHeader, titleFont)
	headerSub = uiLabel("SSD & NVMe diagnostic workspace", 24, 40, 680, 18, 0x00C4B8A8, uiHeader, smallFont)
	versionLabel = uiLabel("WINDOWS x64   |   v1.3.0", 808, 24, 215, 24, uiWhite, uiHeader, sectionFont)
	fullscreenBtn = uiButton("Full screen  F11", 820, 9, 150, 34, idFullscreen)
	setupTitle = uiLabel("01  /  DEVICE SETUP", 27, 89, 280, 24, uiAccent, uiWhite, sectionFont)
	driveLabel = uiLabel("Physical drive", 27, 122, 275, 18, uiMuted, uiWhite, smallFont)
	driveBox = add("COMBOBOX", "", 27, 144, 282, 240, idDrive, 0x210003)
	send(driveBox, 0x160, 680, 0) // CB_SETDROPPEDWIDTH
	scanBtn = uiButton("Scan drives", 27, 179, 282, 32, idScan)
	busLabel = uiLabel("Underlying protocol", 27, 221, 275, 18, uiMuted, uiWhite, smallFont)
	busBox = add("COMBOBOX", "", 27, 242, 282, 180, idBus, 0x210003)
	modeLabel = uiLabel("Drive mode", 27, 276, 275, 18, uiMuted, uiWhite, smallFont)
	modeBox = add("COMBOBOX", "", 27, 297, 282, 180, idMode, 0x210003)
	engineLabel = uiLabel("Controller engine", 27, 331, 275, 18, uiMuted, uiWhite, smallFont)
	engineBox = add("COMBOBOX", "", 27, 352, 282, 320, idEngine, 0x210003)
	send(engineBox, 0x160, 700, 0)
	gdpLabel = uiLabel("ROM GDP (JM SATA only)", 27, 386, 275, 18, uiMuted, uiWhite, smallFont)
	gdpBox = add("COMBOBOX", "", 27, 407, 282, 230, idGDP, 0x210003)
	forceBox = theme(add("BUTTON", "SMI SATA: documented u flag", 27, 441, 282, 25, idForce, 0x10003), uiInk, uiWhite, smallFont)
	noteBox = theme(add("EDIT", "", 27, 474, 282, 115, 0, 0x00210844), uiMuted, uiWhite, smallFont)
	readBtn = uiButton("Read Flash ID", 27, 598, 282, 36, idRead)
	resultHeading = uiLabel("02  /  NAND DIAGNOSTICS", 348, 89, 390, 24, uiAccent, uiWhite, sectionFont)
	openBtn = uiButton("Open reports", 884, 87, 131, 28, idOpen)
	geometryNAND = uiLabel("NAND identification not yet available", 348, 120, 667, 20, uiInk, uiWhite, sectionFont)
	for i, name := range []string{"CHANNELS", "CE / CH", "DIE / CE", "PLANES / DIE"} {
		metricLabels[i] = theme(add("STATIC", name, 348+i*165, 145, 160, 19, 0, 0x81), uiMuted, uiNeutralBg, smallFont)
		metricValues[i] = theme(add("STATIC", "--", 348+i*165, 164, 160, 27, 0, 0x81), uiInk, uiNeutralBg, metricFont)
	}
	geometryDetail = uiLabel("", 348, 171, 667, 32, uiMuted, uiWhite, smallFont)
	mapBtn = uiButton("CH / CE Map", 348, 207, 145, 32, idMap)
	statusBox = uiLabel("Ready", 505, 213, 510, 24, uiMuted, uiWhite, smallFont)
	outputBox = theme(add("EDIT", "", 348, 248, 667, 382, 0, 0x00b008c4|0x00010000), uiInk, uiWhite, monoFont)
	send(outputBox, 0xc5, 0x7ffffffe, 0)
	initMapPanel()
	initLab()
	trainingTitle = uiLabel("INTERSOFT  /  PROFESSIONAL DATA RECOVERY TRAINING", 27, 664, 685, 21, uiAccent, uiWhite, sectionFont)
	trainingNote = uiLabel(trainingHint(""), 27, 685, 685, 20, uiMuted, uiWhite, smallFont)
	trainingButton = uiButton("WhatsApp  +91 98241 44698", 743, 668, 272, 34, idTraining)
	resetGeometry()
	combo(busBox, buses, 0)
	combo(modeBox, modes, 0)
	combo(gdpBox, gdps, 0)
	enable(openBtn, false)
	enable(mapBtn, false)
	layoutReady = true
	resizeDashboard()
	refreshEngines()
	scan()
}
func refreshEngines() {
	d, ok := selectedDrive()
	b := idx(busBox)
	candidates = nil
	if ok && b > 0 && b < len(buses) {
		candidates = engineOrder(all, d, buses[b])
	}
	names := []string{"Select engine (no blind probing)"}
	for _, e := range candidates {
		p := ""
		if recommend(e, d) {
			p = "[model hint] "
		}
		names = append(names, p+e.Title+"  |  "+e.ID)
	}
	combo(engineBox, names, 0)
	updateNote()
}
func updateNote() {
	i := idx(engineBox) - 1
	d, ok := selectedDrive()
	n := "Select the engine manually. No vendor command is sent during enumeration."
	if ok {
		n = d.label() + " | FW: " + d.Firmware + " | Mounted: " + d.Mounted + "\r\n" + n
	}
	if i >= 0 && i < len(candidates) {
		n = candidates[i].Note + "\r\n" + d.label() + " | Mounted: " + d.Mounted
	}
	set(noteBox, n)
	family := ""
	if i >= 0 && i < len(candidates) {
		family = candidates[i].Family
	}
	set(trainingNote, trainingHint(family))
}
func clearMap() {
	currentMap, currentReport = "", ""
	showingMap = false
	hideMapPanel()
	moveOutput(348, 248, 667, 382)
	resetGeometry()
	viewBase, viewShown = MapView{}, MapView{}
	set(mapBtn, "CH / CE Map")
	send(outputBox, 0x30, monoFont, 1)
	enable(mapBtn, false)
}
func driveChanged() {
	clearLabTarget()
	clearMap()
	textBox(outputBox, "")
	d, ok := selectedDrive()
	b := 0
	if ok {
		switch strings.ToUpper(d.Bus) {
		case "SATA", "ATA":
			b = 1
		case "NVME":
			b = 2
		case "SD", "MMC":
			b = 3
		}
	}
	combo(busBox, buses, b)
	combo(modeBox, modes, 0)
	combo(gdpBox, gdps, 0)
	send(forceBox, 0xf1, 0, 0)
	refreshEngines()
	selectPage(activePage)
}

const ps = `$ErrorActionPreference='Stop'; [Console]::OutputEncoding=[System.Text.UTF8Encoding]::new($false); $rows=@(); $w=@(Get-CimInstance Win32_DiskDrive); $ds=@(); try {$ds=@(Get-Disk -ErrorAction Stop)} catch {}; foreach($x in $ds){$m=$w|Where-Object {$_.Index -eq $x.Number}|Select-Object -First 1; $p=@(); try {$p=@(Get-Partition -DiskNumber $x.Number -ErrorAction Stop | Where-Object {$_.DriveLetter -match '^[A-Z]$'} | ForEach-Object {$_.DriveLetter})} catch {}; $rows += [pscustomobject]@{Number=[int]$x.Number; Model=[string]$(if($m.Model){$m.Model}else{$x.FriendlyName}); Bus=[string]$x.BusType; Serial=[string]$x.SerialNumber; UniqueID=[string]$x.UniqueId; Path=[string]$x.Path; Firmware=[string]$x.FirmwareVersion; Size=[uint64]$x.Size; LogicalSector=[uint64]$x.LogicalSectorSize; Boot=[bool]$x.IsBoot; System=[bool]$x.IsSystem; Verified=($null -ne $x.IsBoot -and $null -ne $x.IsSystem); Mounted=($p -join ',')}}; foreach($m in $w){if($null -eq ($ds|Where-Object {$_.Number -eq $m.Index}|Select-Object -First 1)){$rows += [pscustomobject]@{Number=[int]$m.Index; Model=[string]$m.Model; Bus=[string]$m.InterfaceType; Serial=[string]$m.SerialNumber; Path=[string]$m.PNPDeviceID; Firmware=[string]$m.FirmwareRevision; Size=[uint64]$m.Size; Boot=$false; System=$false; Verified=$false; Mounted='unknown'}}}; ConvertTo-Json -InputObject @($rows) -Compress`

func listDrives() ([]Drive, error) {
	p := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	c := exec.Command(p, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", ps)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	b, err := c.Output()
	if err != nil {
		return nil, fmt.Errorf("Windows disk enumeration failed: %w", err)
	}
	var a []Drive
	if err = json.Unmarshal(b, &a); err != nil {
		return nil, err
	}
	return a, nil
}
func scan() {
	if busy {
		return
	}
	clearLabTarget()
	selectPage(1)
	clearMap()
	textBox(outputBox, "")
	setBusy(true)
	set(statusBox, "Scanning Windows disks...")
	go func() {
		a, err := listDrives()
		post(func() {
			setBusy(false)
			if err != nil {
				drives = nil
				combo(driveBox, nil, -1)
				refreshEngines()
				set(statusBox, "Scan failed")
				textBox(outputBox, err.Error())
				return
			}
			drives = a
			var names []string
			for _, d := range a {
				names = append(names, d.label())
			}
			combo(driveBox, names, -1)
			combo(busBox, buses, 0)
			refreshEngines()
			set(statusBox, fmt.Sprintf("%d physical disks; select target", len(a)))
		})
	}()
}
func start() {
	if busy {
		return
	}
	d, ok := selectedDrive()
	i := idx(engineBox) - 1
	if !ok || i < 0 || i >= len(candidates) {
		msg("Select a target and controller-specific engine.", 0x30)
		return
	}
	e := candidates[i]
	if !d.Verified || d.Boot || d.System {
		msg("System, boot and unverified disks are blocked.", 0x30)
		return
	}
	mode := idx(modeBox)
	bus := idx(busBox)
	if bus <= 0 {
		return
	}
	if strings.EqualFold(d.Bus, "NVMe") && buses[bus] != "NVMe" || (strings.EqualFold(d.Bus, "SATA") || strings.EqualFold(d.Bus, "ATA")) && buses[bus] != "SATA" {
		msg("Protocol conflicts with Windows bus. For USB bridges select the actual SSD protocol.", 0x30)
		return
	}
	if mode == 1 && (e.ID == "maxio_nvme_fid" || e.ID == "sg_flash_id" || e.ID == "phison_s12_flash_id") {
		msg("This engine does not document NAND FID reads in ROM mode. No command sent.", 0x30)
		return
	}
	gdp := ""
	if e.ID == "jm_fid" && mode == 1 {
		j := idx(gdpBox)
		if j <= 0 {
			msg("Select the exact GDP file for your confirmed JMicron/Maxio SATA controller. Never guess.", 0x30)
			return
		}
		gdp = gdps[j]
	}
	flags := e.Flags
	force := send(forceBox, 0xf0, 0, 0) == 1
	if force && (e.ID == "smi_flash_id_ata" || e.ID == "smi_flash_id_usb") {
		flags += "u"
	} else if force {
		msg("The u flag applies only to SMI SATA engines.", 0x30)
		return
	}
	if mode == 1 && (e.ID == "smi_flash_id_ata" || e.ID == "smi_flash_id_usb") && !force {
		msg("SMI ROM mode may need the u flag. You can try normal detection first, or explicitly enable it for a confirmed SMI controller.", 0x40)
	}
	warning := "Only proceed if controller and physical disk are confirmed. Original third-party utilities may issue vendor-specific commands, unlock access or change drive state. They are not guaranteed read-only. Use an expendable test disk first; avoid mounted volumes and critical data.\r\n\r\n" + d.label() + "\r\nSerial: " + d.Serial + "\r\nMode: " + modes[mode] + "\r\nEngine: " + e.Title + "\r\n" + e.Note + "\r\nArgument: " + fmt.Sprintf("%d%s", d.Number, flags)
	if gdp != "" {
		warning += "\r\nGDP: " + gdp
	}
	if d.Mounted != "" {
		warning += "\r\nWARNING: Mounted letters: " + d.Mounted
	}
	if msg(warning, 0x34|0x100) != 6 {
		return
	}
	selectPage(1)
	clearMap()
	latestDir = ""
	setBusy(true)
	textBox(outputBox, "Preparing fresh session and rechecking target...\nDo not unplug the drive or terminate the utility while running.")
	set(statusBox, "Running original engine...")
	go func() {
		out, dir := run(d, e, flags, gdp, modes[mode])
		post(func() {
			latestDir = dir
			currentReport = out
			if dir != "" {
				if data, er := os.ReadFile(filepath.Join(dir, "Flash-map.txt")); er == nil {
					currentMap = string(data)
				}
				if data, er := os.ReadFile(filepath.Join(dir, "Flash-map.json")); er == nil {
					var v MapView
					if json.Unmarshal(data, &v) == nil {
						initView(v, e.ID)
					}
				}
			}
			setBusy(false)
			textBox(outputBox, out)
			if currentMap != "" && viewBase.Kind != "" {
				selectPage(2)
			}
			showGeometry(viewBase)
			set(statusBox, "Finished - review evidence and report")
		})
	}()
}
func run(d Drive, e Engine, flags, gdp, mode string) (string, string) {
	base, err := os.UserCacheDir()
	if err != nil {
		return err.Error(), ""
	}
	base = filepath.Join(base, "Intersoft", "FlashID", "Sessions")
	if err = os.MkdirAll(base, 0700); err != nil {
		return err.Error(), ""
	}
	dir, err := os.MkdirTemp(base, time.Now().Format("20060102-150405-"))
	if err != nil {
		return err.Error(), ""
	}
	save := func(s string) (string, string) {
		if err := os.WriteFile(filepath.Join(dir, "Unified-report.txt"), []byte(s), 0600); err != nil {
			s += "\nReport save failed: " + err.Error()
		}
		return s, dir
	}
	exe, err := extractEngine(archive, dir, e)
	if err != nil {
		return save("Archive error: " + err.Error())
	}
	if gdp != "" {
		b, er := os.ReadFile(filepath.Join(dir, gdp))
		if er != nil {
			return save(er.Error())
		}
		if er = os.WriteFile(filepath.Join(dir, "gdp.bin"), b, 0600); er != nil {
			return save(er.Error())
		}
	}
	a, err := listDrives()
	if err != nil {
		return save(err.Error())
	}
	verified := false
	for _, now := range a {
		if sameDrive(d, now) && d.Mounted == now.Mounted && now.Verified && !now.Boot && !now.System {
			verified = true
		}
	}
	if !verified {
		return save("Target changed or cannot be verified; no engine launched.")
	}
	stdout, err := os.Create(filepath.Join(dir, "console.txt"))
	if err != nil {
		return save(err.Error())
	}
	cmd := exec.Command(exe, fmt.Sprintf("%d%s", d.Number, flags))
	cmd.Dir = dir
	cmd.Stdout = stdout
	cmd.Stderr = stdout
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	err = cmd.Run()
	stdout.Close()
	var raw strings.Builder
	entries, _ := os.ReadDir(dir)
	for _, f := range entries {
		if f.IsDir() || !strings.HasSuffix(strings.ToLower(f.Name()), ".txt") {
			continue
		}
		n := strings.ToLower(f.Name())
		if strings.Contains(n, "_smart") || strings.Contains(n, "_ec.") || strings.Contains(n, "_bb.") || strings.Contains(n, "_ppg.") {
			continue
		}
		rf, er := os.Open(filepath.Join(dir, f.Name()))
		if er != nil {
			continue
		}
		b, er := io.ReadAll(io.LimitReader(rf, 4*1024*1024+1))
		rf.Close()
		if er == nil {
			if len(b) > 4*1024*1024 {
				b = append(b[:4*1024*1024], []byte("\n[Truncated; original file retained.]\n")...)
			}
			fmt.Fprintf(&raw, "\n--- %s ---\n%s\n", f.Name(), strings.ToValidUTF8(string(b), "?"))
		}
	}
	r := raw.String()
	head := fmt.Sprintf("Target: %s\nSerial: %s\nEngine: %s\nOperator mode: %s\nProcess exit: %v\n\n", d.label(), d.Serial, e.ID, mode, err)
	mapping, view := flashMapWithView(r, d.Number, err == nil)
	if data, er := json.MarshalIndent(view, "", "  "); er == nil {
		if er = os.WriteFile(filepath.Join(dir, "Flash-map.json"), data, 0600); er != nil {
			mapping += "\nStructured map save failed: " + er.Error()
		}
	}
	mapErr := os.WriteFile(filepath.Join(dir, "Flash-map.txt"), []byte(head+mapping), 0600)
	if mapErr != nil {
		mapping += "\nMap save failed: " + mapErr.Error()
	}
	report := head + summary(r, d.Number, err == nil) + "\n" + mapping + "\nRAW BACKEND OUTPUT\n" + r
	return save(report)
}
func wndProc(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case 0x0005: // WM_SIZE
		if w != 1 {
			resizeDashboard()
		}
		return 0
	case 0x0024: // WM_GETMINMAXINFO
		applyMinTrack(l)
		return 0
	case 0x111:
		id := int(w & 0xffff)
		note := int((w >> 16) & 0xffff)
		if id >= idNavBase && id < idNavBase+len(navNames) {
			selectPage(id - idNavBase)
			return 0
		}
		switch id {
		case idFullscreen:
			toggleFullscreen()
		case idLabAction:
			labClick(false)
		case idLabSecondary:
			labClick(true)
		case idLabOpen:
			p := latestDiagDir
			if p == "" {
				p = latestDir
			}
			if p != "" {
				call(shell, "ShellExecuteW", hwnd, ptr("open"), ptr(p), 0, 0, 1)
			}
		case idScan:
			scan()
		case idDrive:
			if note == 1 {
				driveChanged()
			}
		case idBus:
			if note == 1 {
				refreshEngines()
			}
		case idEngine:
			if note == 1 {
				send(forceBox, 0xf1, 0, 0)
				updateNote()
			}
		case idRead:
			start()
		case idTraining:
			// Open a fixed, public enquiry URL only after an explicit click.
			// No drive identity, report, controller or other user data is transmitted.
			if call(shell, "ShellExecuteW", hwnd, ptr("open"), ptr(trainingWhatsAppURL()), 0, 0, 1) <= 32 {
				msg("Could not open WhatsApp. Contact Intersoft at +91 9824144698.", 0x30)
			}
		case idMap:
			if currentMap != "" && !busy {
				if viewBase.Kind == "" {
					showingMap = !showingMap
					if showingMap {
						textBox(outputBox, currentMap)
						set(mapBtn, "Full Report")
					} else {
						textBox(outputBox, currentReport)
						set(mapBtn, "CH / CE Map")
					}
				} else {
					showMap(!showingMap)
				}
			}
		case idMapMode:
			if note == 1 {
				chooseMapMode()
			}
		case idMapPage:
			if note == 1 && showingMap {
				renderMapPanel()
			}
		case idOpen:
			if latestDir != "" {
				call(shell, "ShellExecuteW", hwnd, ptr("open"), ptr(latestDir), 0, 0, 1)
			}
		}
		return 0
	case 0x138, 0x133, 0x135: // static, edit, button control colours
		return themeStatic(w, l)
	case 0xF: // WM_PAINT
		paintDashboard(h)
		return 0
	case 0x2B: // WM_DRAWITEM
		if drawButton(l) {
			return 1
		}
	case WM_APP:
		select {
		case f := <-events:
			f()
		default:
		}
		return 0
	case 0x10:
		if busy {
			msg("An operation is active. Wait for the original utility to finish. Forced termination may leave the SSD in a changed state.", 0x30)
			return 0
		}
		call(u, "DestroyWindow", h)
		return 0
	case 2:
		call(u, "PostQuitMessage", 0)
		return 0
	}
	return call(u, "DefWindowProcW", h, uintptr(m), w, l)
}

type wndClass struct {
	Style                                                           uint32
	WndProc                                                         uintptr
	ClsExtra, WndExtra                                              int32
	Instance, Icon, Cursor, Background, MenuName, ClassName, IconSm uintptr
	SizeDummy                                                       uint32
}

// WNDCLASSEXW has cbSize first; use WNDCLASSW instead.
type wc struct {
	Style                                                   uint32
	Proc                                                    uintptr
	ClsExtra, WndExtra                                      int32
	Instance, Icon, Cursor, Background, MenuName, ClassName uintptr
}
type message struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	X, Y           int32
	Private        uint32
}

func main() {
	runtime.LockOSThread()
	exe, _ := os.Executable()
	archive = filepath.Join(filepath.Dir(exe), "Flash ID.zip")
	if len(os.Args) > 1 && os.Args[1] == "--archive" && len(os.Args) > 2 {
		archive = os.Args[2]
	}
	// Standard diagnostics can be used without the optional external FID archive.
	if call(shell, "IsUserAnAdmin") == 0 {
		args := ""
		if len(os.Args) > 1 {
			args = `--archive "` + archive + `"`
		}
		r := call(shell, "ShellExecuteW", 0, ptr("runas"), ptr(exe), ptr(args), ptr(filepath.Dir(exe)), 1)
		if r <= 32 {
			msg("Administrator privileges are required.", 0x10)
		}
		return
	}
	instance = call(k, "GetModuleHandleW", 0)
	class := "IntersoftFlashIDWindow"
	classPtr, _ := syscall.UTF16PtrFromString(class)
	c := wc{Proc: syscall.NewCallback(wndProc), Instance: instance, Cursor: call(u, "LoadCursorW", 0, 32512), Background: brush(uiBG), ClassName: uintptr(unsafe.Pointer(classPtr))}
	if call(u, "RegisterClassW", uintptr(unsafe.Pointer(&c))) == 0 {
		msg("Cannot register window", 0x10)
		return
	}
	hwnd = call(u, "CreateWindowExW", 0, ptr(class), ptr("Intersoft Flash ID Lab  |  v1.3.0"), 0x02cf0000, 20, 5, 1226, 755, 0, 0, instance, 0)
	if hwnd == 0 {
		msg("Cannot create window", 0x10)
		return
	}
	layout()
	call(u, "ShowWindow", hwnd, 3) // start maximized
	resizeDashboard()
	call(u, "UpdateWindow", hwnd)
	var m message
	for {
		r := int32(call(u, "GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0))
		if r <= 0 {
			break
		}
		if m.Message == 0x0100 { // F11 even with a child control focused; Esc exits fullscreen
			if m.WParam == 0x7a || (m.WParam == 0x1b && fullScreen) {
				if m.LParam&(1<<30) == 0 {
					toggleFullscreen()
				}
				continue
			}
		}
		call(u, "TranslateMessage", uintptr(unsafe.Pointer(&m)))
		call(u, "DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
}
