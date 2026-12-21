package main

import (
	"testing"
	"time"
)

func TestActivitySpan(t *testing.T) {
	for _, width := range []int{-1, 0, 1, 2, 5, 197, 394} {
		for elapsed := -time.Second; elapsed < 5*time.Second; elapsed += 7 * time.Millisecond {
			l, r := activitySpan(width, elapsed)
			if width <= 0 {
				if l != 0 || r != 0 {
					t.Fatal(width, l, r)
				}
			} else if l < 0 || r <= l || r > width {
				t.Fatal(width, elapsed, l, r)
			}
		}
	}
	l, r := activitySpan(200, 700*time.Millisecond)
	if l != 150 || r != 200 {
		t.Fatal(l, r)
	}
	l, r = activitySpan(200, 1400*time.Millisecond)
	if l != 0 || r != 50 {
		t.Fatal(l, r)
	}
}
