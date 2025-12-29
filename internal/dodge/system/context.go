package system

import (
	"github.com/solarlune/resolv"
	"github.com/wada1001/go_game/internal/dodge/object"
	"github.com/wada1001/go_game/internal/dodge/system/command"
	"github.com/wada1001/go_game/internal/render"
)

type (
	Context struct {
		State object.GameState

		// input
		Pointer *object.Pointer

		Space  *resolv.Space
		Player *object.Player

		// ui
		UIContainer *object.UIContainer

		// events
		ChangeStateEvents []command.ChangeStateEvent

		// buffer
		CreatePlayerCommand []command.CreatePlayerCommand
		RenderCommandBuffer render.CommandBuffer
	}
)

func NewContext() *Context {
	return &Context{
		State:       object.GameStateNone,
		Space:       resolv.NewSpace(900, 1600, 20, 20),
		Pointer:     object.NewPointer(),
		UIContainer: object.NewUIContainer(),
	}
}
