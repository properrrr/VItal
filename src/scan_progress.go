package main

import (
	"fmt"
	"time"
)

// ScanProgress is updated alongside rows under App.mu. Total=-1 means
// the local discovery phase has not yet determined how many mods exist.
type ScanProgress struct {
	Serial         uint64
	Checked, Total int
	Current        string
	Finished       time.Time
	Stopped        bool
}

func (p ScanProgress) fraction() float64 {
	if p.Total <= 0 {
		if p.Total == 0 && !p.Finished.IsZero() && !p.Stopped {
			return 1
		}
		return 0
	}
	f := float64(p.Checked) / float64(p.Total)
	if f > 1 {
		return 1
	}
	if f < 0 {
		return 0
	}
	return f
}

func (p ScanProgress) labels() (string, string) {
	left := "Scanning local files…"
	if !p.Finished.IsZero() {
		left = "Check complete"
		if p.Stopped {
			left = "Check stopped"
		}
	} else if p.Current != "" {
		left = "Checking " + p.Current + "…"
	} else if p.Total >= 0 {
		left = "Preparing mod checks…"
	}
	if p.Total < 0 {
		return left, ""
	}
	return left, fmt.Sprintf("%d of %d mods  ·  %d%%", p.Checked, p.Total, int(p.fraction()*100+0.000001))
}

func (p ScanProgress) visible(now time.Time) bool {
	return p.Serial != 0 && (p.Finished.IsZero() || now.Sub(p.Finished) < 3*time.Second)
}
