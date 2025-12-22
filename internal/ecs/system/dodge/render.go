package dodge

import (
	"image/color"
	"math"

	"github.com/wada1001/go_game/internal/ecs/query"
	"github.com/wada1001/go_game/internal/ecs/res"
	"github.com/yohamta/donburi"
)

const Defaut float64 = 50.0

var a = 0.0

func TestRender(w donburi.World) error {
	entry := query.RenderCommandBuffer.MustFirst(w)
	cb := query.RenderCommandBuffer.Get(entry)

	a += 0.01
	cb.Value = append(cb.Value, res.RectRenderCommand{
		X:        100,
		Y:        100,
		W:        100,
		H:        100,
		CX:       100 / 2,
		CY:       100 / 2,
		Rotation: float64(a),
		Color:    color.White,
	})

	cb.Value = append(cb.Value, res.RectRenderCommand{
		X:        200,
		Y:        200,
		W:        100,
		H:        100,
		CX:       100 / 2,
		CY:       100 / 2,
		Rotation: float64(a),
		Color:    color.White,
	})

	cb.Value = append(cb.Value, res.CircleRenderCommand{
		X:      100 + Defaut*math.Sin(a*180/math.Pi),
		Y:      250,
		Radius: 20,
		Color:  color.White,
	})

	return nil
}

func TestInput(w donburi.World) error {
	pointer := query.Pointer.Get(query.Pointer.MustFirst(w))
	cb := query.RenderCommandBuffer.Get(query.RenderCommandBuffer.MustFirst(w))

	if pointer.Pointers[res.PointerIDMouse].PressedDuration <= 0 {
		return nil
	}

	pos := pointer.Pointers[res.PointerIDMouse].Position

	cb.Value = append(cb.Value, res.CircleRenderCommand{
		X:      pos.X,
		Y:      pos.Y,
		Radius: 20,
		Color:  color.White,
	})

	return nil
}
