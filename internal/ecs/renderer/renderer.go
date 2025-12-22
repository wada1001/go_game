package renderer

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/wada1001/go_game/internal/ecs/query"
	"github.com/wada1001/go_game/internal/ecs/res"
	"github.com/yohamta/donburi"
)

func Render(w donburi.World, screen *ebiten.Image) error {
	entry := query.RenderCommandBuffer.MustFirst(w)
	cb := query.RenderCommandBuffer.Get(entry)

	op := &ebiten.DrawImageOptions{}
	for _, cm := range cb.Value {
		op.GeoM.Reset()

		switch cm := cm.(type) {
		case res.RectRenderCommand:
			img := ebiten.NewImage(int(cm.W), int(cm.H))
			img.Fill(cm.Color)

			op.GeoM.Translate(-cm.CX, -cm.CY)
			op.GeoM.Rotate(cm.Rotation)

			op.GeoM.Translate(cm.CX, cm.CY)
			op.GeoM.Translate(cm.X, cm.Y)

			screen.DrawImage(img, op)
		case res.CircleRenderCommand:
			vector.FillCircle(
				screen,
				float32(cm.X),
				float32(cm.Y),
				float32(cm.Radius),
				cm.Color,
				false,
			)
		}
	}

	cb.Value = cb.Value[:0]
	return nil
}
