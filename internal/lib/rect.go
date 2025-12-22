package lib

type Rect struct {
	Min, Max Vec2
}

func NewRect(min, max Vec2) Rect {
	return Rect{
		Min: min,
		Max: max,
	}
}

func NewRectXYWH(x, y, w, h float64) Rect {
	return Rect{
		Min: Vec2{X: x, Y: y},
		Max: Vec2{X: x + w, Y: y + h},
	}
}

func (r Rect) Width() float64 {
	return r.Max.X - r.Min.X
}

func (r Rect) Height() float64 {
	return r.Max.Y - r.Min.Y
}

func (r Rect) Size() Vec2 {
	return Vec2{
		X: r.Width(),
		Y: r.Height(),
	}
}

func (r Rect) Center() Vec2 {
	return Vec2{
		X: (r.Min.X + r.Max.X) * 0.5,
		Y: (r.Min.Y + r.Max.Y) * 0.5,
	}
}

func (r Rect) Move(delta Vec2) Rect {
	return Rect{
		Min: r.Min.Add(delta),
		Max: r.Max.Add(delta),
	}
}

func (r Rect) Contains(p Vec2) bool {
	return p.X >= r.Min.X &&
		p.X <= r.Max.X &&
		p.Y >= r.Min.Y &&
		p.Y <= r.Max.Y
}

func (r Rect) Intersects(other Rect) bool {
	return r.Min.X < other.Max.X &&
		r.Max.X > other.Min.X &&
		r.Min.Y < other.Max.Y &&
		r.Max.Y > other.Min.Y
}

func (r Rect) Intersection(other Rect) (Rect, bool) {
	minX := max(r.Min.X, other.Min.X)
	minY := max(r.Min.Y, other.Min.Y)
	maxX := min(r.Max.X, other.Max.X)
	maxY := min(r.Max.Y, other.Max.Y)

	if minX >= maxX || minY >= maxY {
		return Rect{}, false
	}

	return Rect{
		Min: Vec2{X: minX, Y: minY},
		Max: Vec2{X: maxX, Y: maxY},
	}, true
}
