package comp

import (
	"image/color"

	"github.com/wada1001/go_game/internal/lib"
)

type (
	FontID uint

	UITransform struct {
		Local, World    lib.Vec2
		Visible, Enable bool
		ZOrder          uint
		IsDirty         bool
	}

	UIText struct {
		Text   string
		FontID FontID
	}

	UIRect struct {
		Rect  lib.Rect
		Color color.Color
	}
)
