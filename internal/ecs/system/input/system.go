package input

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/wada1001/go_game/internal/ecs/query"
	"github.com/wada1001/go_game/internal/ecs/res"
	"github.com/wada1001/go_game/internal/lib"
	"github.com/yohamta/donburi"
)

func ProcessPointer(w donburi.World) error {
	entry := query.Pointer.MustFirst(w)
	pointer := query.Pointer.Get(entry)

	currentCursor := lib.NewVectorFromInt(ebiten.CursorPosition())
	prevMouse := pointer.Pointers[res.PointerIDMouse]

	pointer.Pointers[res.PointerIDMouse] = res.PointerState{
		Position:        lib.NewVectorFromInt(ebiten.CursorPosition()),
		Delta:           currentCursor.Sub(prevMouse.Position),
		Pressed:         inpututil.IsMouseButtonJustPressed(ebiten.MouseButton0),
		PressedDuration: inpututil.MouseButtonPressDuration(ebiten.MouseButton0),
		Released:        inpututil.IsMouseButtonJustReleased(ebiten.MouseButton0),
		Hovered:         prevMouse.Hovered,
		Captured:        prevMouse.Captured,
	}

	// if pointer.Pointers[res.PointerIDMouse].PressedDuration > 0 {
	// 	fmt.Print(1)
	// }

	currentTouch := []ebiten.TouchID{}
	currentTouch = inpututil.AppendJustPressedTouchIDs(currentTouch)

	for _, id := range []res.PointerID{
		res.PointerIDTouch1,
		res.PointerIDTouch2,
		res.PointerIDTouch3,
	} {
		touchID := id.ConvTouchID()
		prevTouch := pointer.Pointers[id]
		touchPosition := lib.NewVectorFromInt(ebiten.TouchPosition(touchID))

		pointer.Pointers[id] = res.PointerState{
			Position:        touchPosition,
			Delta:           touchPosition.Sub(prevTouch.Position),
			PressedDuration: inpututil.TouchPressDuration(touchID),
			Pressed:         slices.Contains(currentTouch, touchID),
			Released:        inpututil.IsTouchJustReleased(touchID),
		}
	}

	return nil
}
