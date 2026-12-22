package main

import "testing"

func TestDashboardLayout(t *testing.T) {
	for _, size := range [][2]int{{1000, 600}, {1024, 650}, {1226, 710}, {1366, 720}, {1920, 1040}, {2560, 1440}, {3840, 2160}} {
		for c := 1; c <= 4; c++ {
			for r := 1; r <= 4; r++ {
				d := computeDashboard(size[0], size[1], c, r)
				inside := func(a, b layoutRect) bool {
					return a.X >= b.X && a.Y >= b.Y && a.right() <= b.right() && a.bottom() <= b.bottom() && a.W > 0 && a.H > 0
				}
				if !inside(d.Setup, layoutRect{0, 0, size[0], size[1]}) || !inside(d.Result, layoutRect{0, 0, size[0], size[1]}) || d.Setup.right() >= d.Result.X {
					t.Fatal(size, d)
				}
				for _, v := range []layoutRect{d.SetupTitle, d.DriveLabel, d.Scan, d.BusLabel, d.ModeLabel, d.EngineLabel, d.GDPLabel, d.Force, d.Note, d.Read} {
					if !inside(v, d.Setup) {
						t.Fatal("setup", size, v)
					}
				}
				for _, v := range []layoutRect{d.ResultTitle, d.Open, d.NAND, d.GeometryDetail, d.MapButton, d.Status, d.Report, d.MapTitle, d.MapLegend, d.MapFallback, d.LabOutput, d.LabAction, d.LabSecondary, d.LabOpen} {
					if !inside(v, d.Result) {
						t.Fatal("result", size, v)
					}
				}
				for i := 0; i < c; i++ {
					if !inside(d.MapHeaders[i], d.Result) {
						t.Fatal("header")
					}
					for j := 0; j < r; j++ {
						v := d.MapCells[i][j]
						if !inside(v, d.Result) || v.bottom() > d.MapLegend.Y || v.H < 40 || v.W < 90 {
							t.Fatal("map", size, c, r, v)
						}
					}
				}
				for i := 0; i < 4; i++ {
					if !inside(d.MetricLabels[i], d.Result) || !inside(d.MetricValues[i], d.Result) {
						t.Fatal("metric")
					}
				}
				for _, v := range d.NavButtons {
					if !inside(v, d.Nav) || v.bottom() > d.NavBottom.Y {
						t.Fatal("nav", size, v)
					}
				}
				if !inside(d.TrainingButton, d.Footer) || d.TrainingTitle.right() > d.TrainingButton.X {
					t.Fatal("footer", size)
				}
			}
		}
	}
}
