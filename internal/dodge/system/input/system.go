package input

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/wada1001/go_game/internal/dodge/object"
	"github.com/wada1001/go_game/internal/dodge/system"
	"github.com/wada1001/go_game/internal/lib"
)

type (
	System struct {
		ctx *system.Context
	}
)

func New(ctx *system.Context) *System {
	return &System{
		ctx: ctx,
	}
}

func (s *System) Run() error {
	pos := lib.NewVectorFromInt(ebiten.CursorPosition())

	hit := s.ctx.UIContainer.HitTest(pos)
	s.ctx.Pointer.PointerStates[object.PointerIDMouse] = object.PointerState{
		IsRelease:     inpututil.IsMouseButtonJustReleased(0),
		IsPressed:     inpututil.IsMouseButtonJustPressed(0),
		PressDuration: inpututil.MouseButtonPressDuration(0),

		Hover: hit,
	}

	pos2 := lib.NewVectorFromInt(ebiten.TouchPosition(0))
	hit2 := s.ctx.UIContainer.HitTest(pos2)

	justPressTouchIDs := inpututil.AppendJustPressedTouchIDs([]ebiten.TouchID{})
	s.ctx.Pointer.PointerStates[object.PointerIDTouch] = object.PointerState{
		IsRelease:     inpututil.IsTouchJustReleased(0),
		IsPressed:     slices.Contains(justPressTouchIDs, 0),
		PressDuration: inpututil.TouchPressDuration(0),

		Hover: hit2,
	}

	return nil
}
