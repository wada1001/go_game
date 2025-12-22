package res

import "image/color"

type (
	RenderCommand interface {
		Priority() uint
	}

	RectRenderCommand struct {
		X, Y     float64
		W, H     float64
		CX, CY   float64
		Rotation float64
		Color    color.Color
		Order    uint
	}

	CircleRenderCommand struct {
		X, Y   float64
		Radius float64
		Color  color.Color
		Order  uint
	}
)

func (c RectRenderCommand) Priority() uint {
	return c.Order
}

func (c CircleRenderCommand) Priority() uint {
	return c.Order
}
