package main

import "time"

// The app release check has no measurable total. Animate a bounded segment
// rather than falsely reporting the network request as a percentage.
func activitySpan(width int, elapsed time.Duration) (left, right int) {
	if width <= 0 {
		return 0, 0
	}
	if elapsed < 0 {
		elapsed = 0
	}
	segment := width / 4
	if segment < 1 {
		segment = 1
	}
	const cycle = 1400 * time.Millisecond
	phase := float64(elapsed%cycle) / float64(cycle)
	// Slide the segment back and forth, keeping it entirely visible.
	if phase >= .5 {
		phase = 1 - phase
	}
	left = int(phase * 2 * float64(width-segment))
	return left, left + segment
}
