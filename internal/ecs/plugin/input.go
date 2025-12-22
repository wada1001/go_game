package plugin

import (
	"github.com/wada1001/go_game/internal/ecs/app"
	"github.com/wada1001/go_game/internal/ecs/query"
	"github.com/wada1001/go_game/internal/ecs/res"
	"github.com/wada1001/go_game/internal/ecs/system/input"
	"github.com/wada1001/go_game/internal/ecs/system/scheduler"
)

func Input(e *app.App) {
	entry := e.World.Create(query.Pointer)
	query.Pointer.SetValue(e.World.Entry(entry), res.Pointer{
		Pointers: map[res.PointerID]res.PointerState{},
	})

	e.Scheduler.Append([]*scheduler.Schedule{
		{
			Phase:    scheduler.SchedulePhaseInput,
			Priority: 100,
			System:   input.ProcessPointer,
		},
	})
	e.Scheduler.Build()
}
