package gameui

import (
	"github.com/wada1001/go_game/internal/dodge/object"
	"github.com/wada1001/go_game/internal/dodge/system"
	"github.com/wada1001/go_game/internal/render"
)

// TODO いっそのことctxに実装すればいい
type (
	System struct {
		ctx *system.Context
	}
)

func New(
	ctx *system.Context,
) *System {
	return &System{
		ctx: ctx,
	}
}

func (s *System) Run() error {
	for _, child := range s.ctx.UIContainer.RootNode.Children {
		s.Render(child, s.ctx.UIContainer.UIs)
	}

	return nil
}

func (s *System) Render(node *object.UINode, uiMap map[object.UINodeID]*object.UI) {
	if node.ID == object.UINodeIDInvalid {
		return
	}

	current, ok := uiMap[node.ID]
	if !ok {
		return
	}

	if !current.Visible {
		return
	}

	if current.State.Text != "" {
		s.ctx.RenderCommandBuffer.Add(render.TextCommand{
			X:     current.State.Rect.Min.X,
			Y:     current.State.Rect.Min.Y,
			Text:  current.State.Text,
			Size:  current.State.TextSize,
			Color: current.State.Color,
			Order: current.State.Order,
		})
		return
	}

	s.ctx.RenderCommandBuffer.Add(render.RectCommand{
		X:     current.State.Rect.Min.X,
		Y:     current.State.Rect.Min.Y,
		W:     current.State.Rect.Width(),
		H:     current.State.Rect.Height(),
		Color: current.State.Color,
		Fill:  current.State.Fill,
		Order: current.State.Order,
	})

	if len(node.Children) == 0 {
		return
	}

	for _, child := range node.Children {
		s.Render(child, uiMap)
	}
}
