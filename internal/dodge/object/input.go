package object

type (
	PointerID uint

	Pointer struct {
		PointerStates map[PointerID]PointerState
	}

	PointerState struct {
		IsRelease     bool
		IsPressed     bool
		PressDuration int

		Hover UINodeID
	}
)

const (
	PointerIDTouch PointerID = iota
	PointerIDMouse
)

func NewPointer() *Pointer {
	return &Pointer{
		PointerStates: map[PointerID]PointerState{
			PointerIDTouch: {},
			PointerIDMouse: {},
		},
	}
}

func (p *Pointer) Read(id PointerID) PointerState {
	state, ok := p.PointerStates[id]
	if !ok {
		return PointerState{}
	}

	return state
}
