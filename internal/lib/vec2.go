package lib

import "math"

type (
	Vec2 struct {
		X, Y float64
	}
)

func NewVec2(x, y float64) Vec2 {
	return Vec2{X: x, Y: y}
}

func NewVectorFromInt(x, y int) Vec2 {
	return Vec2{X: float64(x), Y: float64(y)}
}

func (v Vec2) Add(other Vec2) Vec2 {
	return Vec2{
		X: v.X + other.X,
		Y: v.Y + other.Y,
	}
}

func (v Vec2) Sub(other Vec2) Vec2 {
	return Vec2{
		X: v.X - other.X,
		Y: v.Y - other.Y,
	}
}

func (v Vec2) Mul(other Vec2) Vec2 {
	return Vec2{
		X: v.X * other.X,
		Y: v.Y * other.Y,
	}
}

func (v Vec2) Scale(s float64) Vec2 {
	return Vec2{
		X: v.X * s,
		Y: v.Y * s,
	}
}

func (v Vec2) Dot(other Vec2) float64 {
	return v.X*other.X + v.Y*other.Y
}

func (v Vec2) LenSq() float64 {
	return v.X*v.X + v.Y*v.Y
}

func (v Vec2) Len() float64 {
	return math.Sqrt(v.LenSq())
}

func (v Vec2) Normalize() Vec2 {
	len := v.Len()
	if len == 0 {
		return Vec2{}
	}
	inv := 1.0 / len
	return Vec2{
		X: v.X * inv,
		Y: v.Y * inv,
	}
}

func (v Vec2) Distance(other Vec2) float64 {
	return v.Sub(other).Len()
}

func (v Vec2) Lerp(other Vec2, t float64) Vec2 {
	return Vec2{
		X: v.X + (other.X-v.X)*t,
		Y: v.Y + (other.Y-v.Y)*t,
	}
}

func (v Vec2) ClampLen(max float64) Vec2 {
	lenSq := v.LenSq()
	if lenSq == 0 || lenSq <= max*max {
		return v
	}
	return v.Normalize().Scale(max)
}

func (v Vec2) Perp() Vec2 {
	return Vec2{
		X: -v.Y,
		Y: v.X,
	}
}

func (v Vec2) Angle() float64 {
	return math.Atan2(v.Y, v.X)
}
