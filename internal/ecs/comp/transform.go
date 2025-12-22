package comp

import "github.com/wada1001/go_game/internal/lib"

type (
	Transform struct {
		Local, World lib.Vec2
		Scale        float64
		Rotation     float64
	}
)
