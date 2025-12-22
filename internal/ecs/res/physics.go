package res

import (
	"github.com/wada1001/go_game/internal/lib"
	"github.com/yohamta/donburi"
)

type (
	PhysicsConfig struct {
		CellSize        float64
		MaxObjectRadius float64
		AABBMargin      float64
		MaxVelocity     float64
	}

	StaticGrid struct {
		CellSize float32
		Cells    map[int][]GridCellInfo
	}

	DynamicGrid struct {
		CellSize float32
		Cells    map[int][]GridCellInfo
	}

	GridCellInfo struct {
		ID   donburi.Entity
		AABB lib.Rect
	}

	CollisionResult struct {
		Normal lib.Vec2
		Depth  float32
		// Other  Entity
	}
)

func CellKey(x, y int) int {
	return (x << 16) | (y & 0xFFFF)
}
