package render

import (
	"bytes"

	_ "embed"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

//go:embed MPLUS1p-Light.ttf
var fontFile []byte

var (
	mplusFaceSource *text.GoTextFaceSource
)

func Test() {
	if s, err := text.NewGoTextFaceSource(bytes.NewReader(fontFile)); err == nil {
		mplusFaceSource = s
	}
}

func Render(screen *ebiten.Image, command Command) {
	op := &text.DrawOptions{}

	switch cm := command.(type) {
	case TextCommand:
		op.GeoM.Reset()
		op.GeoM.Translate(cm.X, cm.Y)
		op.ColorScale.ScaleWithColor(cm.Color)

		text.Draw(screen, cm.Text, &text.GoTextFace{
			Source: mplusFaceSource,
			Size:   cm.Size,
		}, op)
	case RectCommand:
		if cm.Fill {
			vector.FillRect(screen, float32(cm.X), float32(cm.Y), float32(cm.W), float32(cm.H), cm.Color, true)
		} else {
			vector.StrokeRect(screen, float32(cm.X), float32(cm.Y), float32(cm.W), float32(cm.H), 1.0, cm.Color, true)
		}
	case CircleCommand:
		if cm.Fill {
			vector.FillCircle(screen, float32(cm.X), float32(cm.Y), float32(cm.Radius), cm.Color, true)
		} else {
			vector.StrokeCircle(screen, float32(cm.X), float32(cm.Y), float32(cm.Radius), 1.0, cm.Color, true)
		}
	}
}
