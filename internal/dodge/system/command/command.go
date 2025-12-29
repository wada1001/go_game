package command

import "github.com/wada1001/go_game/internal/dodge/object"

type (
	// CreatePlayerCommand struct {
	// 	// need vars
	// }

	CreatePlayerCommand struct {
		// need vars
	}

	ChangeStateEvent struct {
		Next object.GameState
	}
)
