package main

// Layout uses client pixels. Windows scales the application at its normal DPI
// compatibility setting; no change to the device or report state is necessary.
const minClientWidth, minClientHeight = 1000, 600

type layoutRect struct{ X, Y, W, H int }

func (r layoutRect) right() int  { return r.X + r.W }
func (r layoutRect) bottom() int { return r.Y + r.H }

type dashboardLayout struct {
	Header, Nav, Setup, Result, Footer                                                                                         layoutRect
	HeaderTitle, HeaderSub, Version, Fullscreen                                                                                layoutRect
	NavTitle, NavBottom                                                                                                        layoutRect
	NavButtons                                                                                                                 [9]layoutRect
	SetupTitle, DriveLabel, Drive, Scan, BusLabel, Bus, ModeLabel, Mode, EngineLabel, Engine, GDPLabel, GDP, Force, Note, Read layoutRect
	ResultTitle, Open, NAND, GeometryDetail, MapButton, Status, Report                                                         layoutRect
	MetricLabels, MetricValues                                                                                                 [4]layoutRect
	MapTitle, MapMode, MapPage, MapFallback, MapLegend                                                                         layoutRect
	MapHeaders                                                                                                                 [4]layoutRect
	MapCells                                                                                                                   [4][4]layoutRect
	LabTitle, LabHint, LabInput, LabAction, LabSecondary, LabOpen, LabOutput                                                   layoutRect
	TrainingTitle, TrainingHint, TrainingButton                                                                                layoutRect
}

func bounded(v, lo, hi int) int { return max(lo, min(v, hi)) }
func computeDashboard(w, h, columns, rows int) dashboardLayout {
	// Min tracking prevents normal windows below this size. Clamp layout for
	// transient WM_SIZE events while minimizing or changing styles.
	w = max(w, minClientWidth)
	h = max(h, minClientHeight)
	var d dashboardLayout
	const gap = 10
	navW := bounded(w*15/100, 156, 210)
	setupW := bounded(w*23/100, 240, 340)
	top, bottom := 66, h-58
	d.Header = layoutRect{0, 0, w, 56}
	d.Nav = layoutRect{0, 56, navW, h - 56}
	d.Setup = layoutRect{navW + gap, top, setupW, bottom - top}
	d.Result = layoutRect{d.Setup.right() + gap, top, w - d.Setup.right() - 2*gap, bottom - top}
	d.Footer = layoutRect{navW + gap, bottom + gap, w - navW - 2*gap, 48}
	d.HeaderTitle = layoutRect{16, 5, w - 410, 29}
	d.HeaderSub = layoutRect{18, 34, w - 410, 18}
	d.Version = layoutRect{w - 344, 17, 170, 22}
	d.Fullscreen = layoutRect{w - 164, 10, 150, 36}
	d.NavTitle = layoutRect{12, top + 12, navW - 24, 23}
	for i := range d.NavButtons {
		d.NavButtons[i] = layoutRect{8, top + 43 + i*38, navW - 16, 33}
	}
	d.NavBottom = layoutRect{12, bottom - 24, navW - 24, 32}
	x, y, iw := d.Setup.X+12, d.Setup.Y, d.Setup.W-24
	d.SetupTitle = layoutRect{x, y + 10, iw, 25}
	d.DriveLabel = layoutRect{x, y + 40, iw, 18}
	d.Drive = layoutRect{x, y + 58, iw, 240}
	d.Scan = layoutRect{x, y + 88, iw, 29}
	d.BusLabel = layoutRect{x, y + 125, iw, 18}
	d.Bus = layoutRect{x, y + 143, iw, 180}
	d.ModeLabel = layoutRect{x, y + 174, iw, 18}
	d.Mode = layoutRect{x, y + 192, iw, 180}
	d.EngineLabel = layoutRect{x, y + 223, iw, 18}
	d.Engine = layoutRect{x, y + 241, iw, 320}
	d.GDPLabel = layoutRect{x, y + 272, iw, 18}
	d.GDP = layoutRect{x, y + 290, iw, 230}
	d.Force = layoutRect{x, y + 322, iw, 26}
	d.Read = layoutRect{x, bottom - 43, iw, 33}
	d.Note = layoutRect{x, y + 352, iw, max(18, d.Read.Y-y-358)}
	x, y, iw = d.Result.X+12, d.Result.Y, d.Result.W-24
	d.ResultTitle = layoutRect{x, y + 10, iw - 125, 26}
	d.Open = layoutRect{x + iw - 117, y + 9, 117, 28}
	d.NAND = layoutRect{x, y + 42, iw, 21}
	for i := 0; i < 4; i++ {
		left := x + i*(iw+6)/4
		right := x + (i+1)*(iw+6)/4 - 6
		d.MetricLabels[i] = layoutRect{left, y + 67, right - left, 19}
		d.MetricValues[i] = layoutRect{left, y + 86, right - left, 27}
	}
	d.GeometryDetail = layoutRect{x, y + 118, iw, 31}
	d.MapButton = layoutRect{x, y + 151, 132, 30}
	d.Status = layoutRect{x + 142, y + 156, iw - 142, 24}
	d.Report = layoutRect{x, y + 188, iw, bottom - y - 200}
	d.MapTitle = layoutRect{x, y + 185, iw, 21}
	split := iw * 60 / 100
	d.MapMode = layoutRect{x, y + 207, split - 6, 220}
	d.MapPage = layoutRect{x + split, y + 207, iw - split, 220}
	d.MapLegend = layoutRect{x, bottom - 30, iw, 26}
	d.MapFallback = layoutRect{x, y + 239, iw, bottom - y - 274}
	columns = bounded(columns, 1, 4)
	rows = bounded(rows, 1, 4)
	cardGap := 6
	groupY := y + 237
	cellsY := groupY + 28
	cellH := min(116, (d.MapLegend.Y-cellsY-4-(rows-1)*5)/rows)
	for i := 0; i < columns; i++ {
		left := x + i*(iw+cardGap)/columns
		right := x + (i+1)*(iw+cardGap)/columns - cardGap
		d.MapHeaders[i] = layoutRect{left, groupY, right - left, 24}
		for j := 0; j < rows; j++ {
			d.MapCells[i][j] = layoutRect{left, cellsY + j*(cellH+5), right - left, cellH}
		}
	}
	d.LabTitle = layoutRect{x, y + 10, iw, 34}
	d.LabHint = layoutRect{x, y + 50, iw, 62}
	d.LabInput = layoutRect{x, y + 119, iw, 30}
	for i, r := range []*layoutRect{&d.LabAction, &d.LabSecondary, &d.LabOpen} {
		left := x + i*(iw+6)/3
		right := x + (i+1)*(iw+6)/3 - 6
		*r = layoutRect{left, y + 159, right - left, 38}
	}
	d.LabOutput = layoutRect{x, y + 208, iw, bottom - y - 220}
	x, y, iw = d.Footer.X+12, d.Footer.Y, d.Footer.W-24
	d.TrainingTitle = layoutRect{x, y + 4, iw - 240, 21}
	d.TrainingHint = layoutRect{x, y + 25, iw - 240, 19}
	d.TrainingButton = layoutRect{x + iw - 228, y + 7, 228, 34}
	return d
}
