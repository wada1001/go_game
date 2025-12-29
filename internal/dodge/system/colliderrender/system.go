package colliderrender

import (
	"github.com/solarlune/resolv"
	"github.com/wada1001/go_game/internal/dodge/system"
	"github.com/wada1001/go_game/internal/lib"
	"github.com/wada1001/go_game/internal/render"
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
	s.ctx.Space.ForEachShape(func(shape resolv.IShape, index, maxCount int) bool {
		bounds := shape.Bounds()
		s.ctx.RenderCommandBuffer.Add(render.RectCommand{
			X:     bounds.Min.X,
			Y:     bounds.Min.Y,
			W:     bounds.Width(),
			H:     bounds.Height(),
			Color: lib.Green,
			Order: 100,
		})
		return true
	})

	return nil
}
