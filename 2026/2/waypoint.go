package main

import (
	"iter"
	"slices"
	"strings"
)

type Waypoint struct {
	pattern []string
	current string
}

func NewWaypoint(pattern string) *Waypoint {
	p := strings.Split(pattern, "")

	return &Waypoint{
		pattern: p,
		current: p[0],
	}
}

func (w *Waypoint) All() iter.Seq[string] {
	return func(yield func(string) bool) {
		for {
			currentIndex := slices.Index(w.pattern, w.current)

			isInit := w.current != ""
			isAtEnd := currentIndex+1 >= len(w.pattern)

			if !isInit || isAtEnd {
				w.current = w.pattern[0]
			} else {
				w.current = w.pattern[currentIndex+1]
			}

			if !yield(w.current) {
				return
			}
		}
	}
}

// r (6), y (2), or b (4)
// r6,y2,b4
func (w *Waypoint) GetValue() int {
	// roygbv
	// 654321
	//
	cloned := slices.Clone(w.pattern) // roygbv
	slices.Reverse(cloned)            // vbgyor
	return slices.Index(cloned, w.current) + 1
}

// func (w *Waypoint) LongestFor(program string) string {
// 	for colour := range w.All() {
// 		if slices.Contains(strings.Split(program, ""), colour) {
// 			return colour
// 		}
// 	}
//
// 	return w.current
// }
