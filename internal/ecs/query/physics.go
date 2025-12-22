package query

import (
	"github.com/wada1001/go_game/internal/ecs/comp"
	"github.com/wada1001/go_game/internal/ecs/res"
	"github.com/yohamta/donburi"
)

var (
	BodyTypeStatic    = donburi.NewTag(comp.BodyTypeStatic)
	BodyTypeKinematic = donburi.NewTag(comp.BodyTypeKinematic)
	BodyTypeDynamic   = donburi.NewTag(comp.BodyTypeDynamic)

	PhysicsConfig = donburi.NewComponentType[res.PhysicsConfig]()
	StaticGrid    = donburi.NewComponentType[res.StaticGrid]()
	DynamicGrid   = donburi.NewComponentType[res.DynamicGrid]()
)
