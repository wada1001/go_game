package scheduler

import (
	"sort"

	"github.com/yohamta/donburi"
)

type (
	System        func(w donburi.World) error
	SchedulePhase uint

	Schedule struct {
		Phase    SchedulePhase
		Priority uint
		System   System
	}

	Scheduler []*Schedule
)

const (
	SchedulePhaseInput SchedulePhase = iota
	SchedulePhaseKinematic
	SchedulePhasePhysics
	SchedulePhaseLatePhysics
	SchedulePhaseLogic
	SchedulePhaseCommandBuffer
	SchedulePhaseUpdateTransform
	SchedulePhaseRender
)

func (s *Scheduler) Append(schedules []*Schedule) {
	*s = append(*s, schedules...)
}

func (s Scheduler) Build() {
	sort.Slice(s, func(i, j int) bool {
		if s[i].Phase != s[j].Phase {
			return s[i].Phase < s[j].Phase
		}
		return s[i].Priority < s[j].Priority
	})
}

func (s Scheduler) Update(w donburi.World) error {
	for _, schedule := range s {
		if err := schedule.System(w); err != nil {
			return err
		}
	}
	return nil
}
