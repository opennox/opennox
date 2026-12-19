package server

import (
	"testing"

	"github.com/opennox/libs/types"
)

func TestLineTraceXxxDoor(t *testing.T) {
	// The door at (99, 122) extends by (23, -23). These are ordered
	// endpoints, so RectFromPointsf would change the segment.
	hinge, tip := types.Ptf(99, 122), types.Ptf(122, 99)
	for _, tc := range []struct {
		name     string
		from, to types.Pointf
		want     bool
	}{
		{"crossing", types.Ptf(108, 108), types.Ptf(112, 112), true},
		{"reverse crossing", types.Ptf(112, 112), types.Ptf(108, 108), true},
		{"miss inside bounds", types.Ptf(100, 103), types.Ptf(105, 103), false},
		{"parallel", types.Ptf(108, 112), types.Ptf(112, 108), false},
		{"outside bounds", types.Ptf(90, 90), types.Ptf(94, 94), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := types.Rectf{Min: tc.from, Max: tc.to}
			door := types.Rectf{Min: hinge, Max: tip}
			if got := LineTraceXxx(path, door); got != tc.want {
				t.Fatalf("LineTraceXxx(%v, %v) = %v, want %v", path, door, got, tc.want)
			}
		})
	}
}
