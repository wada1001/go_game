package lib

type (
	PointerID int
	Pointer   map[PointerID]*PointerState

	PointerState struct {
		JustPressed, JustReleased bool
	}
)

const (
	PointerIDTouch1 PointerID = iota
	PointerIDTouch2
	PointerIDMouse
)

func NewPointer() Pointer {
	return map[PointerID]*PointerState{
		PointerIDTouch1: {},
		PointerIDTouch2: {},
		PointerIDMouse:  {},
	}
}
