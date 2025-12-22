package plugin

import (
	"github.com/wada1001/go_game/internal/ecs/app"
	"github.com/wada1001/go_game/internal/ecs/system/dodge"
	"github.com/wada1001/go_game/internal/ecs/system/scheduler"
)

func Dodge(e *app.App) {
	e.Scheduler.Append([]*scheduler.Schedule{
		{
			Phase:    scheduler.SchedulePhaseLogic,
			Priority: 100,
			System:   dodge.TestRender,
		},
		{
			Phase:    scheduler.SchedulePhaseLogic,
			Priority: 102,
			System:   dodge.TestInput,
		},
	})
	e.Scheduler.Build()
}
