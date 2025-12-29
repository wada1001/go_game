package gamephysics

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/solarlune/resolv"
	"github.com/wada1001/go_game/internal/dodge/object"
	"github.com/wada1001/go_game/internal/dodge/system"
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
	delta := 1.0 / float64(ebiten.TPS()) * 20

	s.ctx.Player.Body.Move(0, 9.8*delta)

	s.ctx.Player.Body.IntersectionTest(resolv.IntersectionTestSettings{
		TestAgainst: s.ctx.Player.Body.SelectTouchingCells(4).FilterShapes().ByTags(object.StaticTag),
		OnIntersect: func(set resolv.IntersectionSet) bool {
			s.ctx.Player.Body.SetPositionVec(
				s.ctx.Player.Body.Position().Add(set.MTV),
			)
			return true
		},
	})

	return nil
}
