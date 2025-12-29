package cleanup

import "github.com/wada1001/go_game/internal/dodge/system"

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
	s.ctx.ChangeStateEvents = s.ctx.ChangeStateEvents[:0]

	return nil
}
