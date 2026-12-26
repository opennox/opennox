package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestMapTraceVision(t *testing.T) {
	s := new(Server)
	s.Map.Init()
	defer s.Map.Free()
	if s.Walls.Init() == 0 {
		t.Fatal("cannot initialize walls")
	}
	defer s.Walls.Free()

	// The door angle is stored at offset 12 in its update data.
	var doorData [4]uint32
	door := &Object{
		ObjClass:   object.ClassDoor,
		ObjFlags:   object.FlagActive | object.FlagShadow,
		PosVec:     types.Ptf(1679, 4531),
		UpdateData: unsafe.Pointer(&doorData),
	}
	door.NewPos = door.PosVec
	door.Shape.Kind = ShapeKindCircle
	door.Shape.Circle.R = 32
	s.Map.AddObjectToIndex(door)

	box := &Object{ObjFlags: object.FlagActive | object.FlagShadow, PosVec: types.Ptf(100, 100)}
	box.NewPos = box.PosVec
	box.Shape.Kind = ShapeKindBox
	box.Shape.Box = ShapeBox{W: 20, H: 20}
	box.Shape.Box.Calc()
	s.Map.AddObjectToIndex(box)

	check := func(t *testing.T, a, b types.Pointf, want bool) {
		t.Helper()
		from, to := &Object{PosVec: a}, &Object{PosVec: b}
		if got := s.MapTraceVision(from, to); got != want {
			t.Errorf("MapTraceVision(%v, %v) = %v, want %v", a, b, got, want)
		}
	}
	t.Run("door", func(t *testing.T) {
		// Same sight line on war01a. Only the rotated panel crosses it.
		a, b := types.Ptf(1629, 4513), types.Ptf(1697, 4581)
		check(t, a, b, true)
		doorData[3] = 24
		check(t, a, b, false)
		check(t, b, a, false)
		// This ray only crosses the reflected panel.
		doorData[3] = 8
		check(t, types.Ptf(1678, 4512), types.Ptf(1685, 4512), true)
		// The sight line itself can also have a negative slope.
		doorData[3] = 16
		check(t, types.Ptf(1688, 4545), types.Ptf(1692, 4541), false)
	})
	// Nox 1.2b excludes the start of the door segment but includes its tip.
	t.Run("door segment start", func(t *testing.T) {
		doorData[3] = 0
		check(t, types.Ptf(1681, 4533.875), types.Ptf(1683, 4533.875), true)
	})
	t.Run("door segment tip", func(t *testing.T) {
		doorData[3] = 0
		check(t, types.Ptf(1655, 4508), types.Ptf(1657, 4508), false)
	})
	t.Run("box", func(t *testing.T) {
		// Cross each edge separately, then miss inside the bounding box.
		check(t, types.Ptf(90, 90), types.Ptf(96, 96), false)
		check(t, types.Ptf(110, 90), types.Ptf(104, 96), false)
		check(t, types.Ptf(110, 110), types.Ptf(104, 104), false)
		check(t, types.Ptf(90, 110), types.Ptf(96, 104), false)
		check(t, types.Ptf(88, 89), types.Ptf(91, 89), true)
	})
}
