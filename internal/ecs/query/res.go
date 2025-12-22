package query

import (
	"github.com/wada1001/go_game/internal/ecs/res"
	"github.com/yohamta/donburi"
)

var (
	RenderCommandBuffer = donburi.NewComponentType[res.Buffer[res.RenderCommand]]()
	Pointer             = donburi.NewComponentType[res.Pointer]()
)
