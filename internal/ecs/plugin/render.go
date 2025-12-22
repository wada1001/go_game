package plugin

import (
	"github.com/wada1001/go_game/internal/ecs/app"
	"github.com/wada1001/go_game/internal/ecs/query"
	"github.com/wada1001/go_game/internal/ecs/res"
)

func Render(e *app.App) {
	entry := e.World.Create(query.RenderCommandBuffer)
	query.RenderCommandBuffer.SetValue(e.World.Entry(entry), res.Buffer[res.RenderCommand]{
		Value: []res.RenderCommand{},
	})
}
