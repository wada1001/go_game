package titleinput

import (
	"github.com/wada1001/go_game/internal/dodge/object"
	"github.com/wada1001/go_game/internal/dodge/system"
	"github.com/wada1001/go_game/internal/dodge/system/command"
)

type (
	System struct {
		ctx *system.Context
	}
)

func New(
	ctx *system.Context,
) *System {
	return &System{
		ctx: ctx,
	}
}

func (s *System) Run() error {
	state := s.ctx.Pointer.Read(object.PointerIDMouse)
	if !state.IsRelease {
		return nil
	}

	if state.Hover == object.UINodeIDInvalid {
		return nil
	}

	hover := s.ctx.UIContainer.FindUI(state.Hover)
	if hover == nil {
		return nil
	}

	if hover.State.Key != object.UIKeyTitleStartButton {
		return nil
	}

	s.ctx.ChangeStateEvents = append(s.ctx.ChangeStateEvents, command.ChangeStateEvent{
		Next: object.GameStateGame,
	})

	return nil
}
