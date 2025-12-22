package comp

import "github.com/wada1001/go_game/internal/lib"

type (
	BodyType uint8

	PhysicsTransform struct {
		Pos      lib.Vec2
		Velocity lib.Vec2
	}

	RectCollider struct {
		Offset   lib.Vec2
		HalfSize lib.Vec2
	}

	CircleCollider struct {
		Offset lib.Vec2
		Radius float64
	}
)

const (
	BodyTypeStatic BodyType = iota
	BodyTypeKinematic
	BodyTypeDynamic
)

func (c *RectCollider) GetAABB(pos lib.Vec2) lib.Rect {
	return lib.Rect{
		Min: lib.NewVec2(pos.X-c.HalfSize.X, pos.Y-c.HalfSize.Y),
		Max: lib.NewVec2(pos.X+c.HalfSize.X, pos.Y+c.HalfSize.Y),
	}
}

func (c *CircleCollider) GetAABB(pos lib.Vec2) lib.Rect {
	return lib.Rect{
		Min: lib.NewVec2(pos.X-c.Radius, pos.Y-c.Radius),
		Max: lib.NewVec2(pos.X+c.Radius, pos.Y+c.Radius),
	}
}
