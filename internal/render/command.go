package render

import "image/color"

type (
	CommandBuffer []Command

	Command interface {
		Priority() uint
	}

	RectCommand struct {
		X, Y  float64
		H, W  float64
		Color color.Color
		Fill  bool
		Order uint
	}

	CircleCommand struct {
		X, Y   float64
		Radius float64
		Color  color.Color
		Fill   bool
		Order  uint
	}

	TextCommand struct {
		Text  string
		X, Y  float64
		Size  float64
		Color color.Color
		Order uint
	}
)

func (c RectCommand) Priority() uint {
	return c.Order
}

func (c CircleCommand) Priority() uint {
	return c.Order
}

func (c TextCommand) Priority() uint {
	return c.Order
}

func (cb *CommandBuffer) Add(cmd Command) {
	*cb = append(*cb, cmd)
}

func (cb *CommandBuffer) Clear() {
	*cb = (*cb)[:0]
}
