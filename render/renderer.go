package render

import "fmt"

type (
	Command interface {
		Priority() uint
	}

	RectCommand struct {
	}

	CircleCommand struct {
	}
)

func Render(commands []Command) {
	for _, command := range commands {
		switch cm := command.(type) {
		case *RectCommand:
			fmt.Print(cm)
		case *CircleCommand:
			fmt.Print(cm)
		}
	}
}
func (c *RectCommand) Priority() uint {
	return 0
}

func (c *CircleCommand) Priority() uint {
	return 0
}
