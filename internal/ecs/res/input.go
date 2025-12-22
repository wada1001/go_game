package res

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wada1001/go_game/internal/lib"
	"github.com/yohamta/donburi"
)

type (
	PointerPhase uint
	PointerID    uint

	Pointer struct {
		Pointers map[PointerID]PointerState
	}

	PointerState struct {
		Position lib.Vec2
		Delta    lib.Vec2

		PressedDuration int
		Pressed         bool
		Released        bool

		Hovered  donburi.Entity
		Captured donburi.Entity
	}
)

const (
	PointerIDTouch1 PointerID = iota
	PointerIDTouch2
	PointerIDTouch3
	PointerIDMouse
)

func (p PointerID) ConvTouchID() ebiten.TouchID {
	return ebiten.TouchID(p)
}
