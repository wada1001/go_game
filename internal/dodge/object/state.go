package object

type (
	GameState uint
)

const (
	GameStateNone GameState = iota
	GameStateTitle
	GameStateGame
	GameStateResult
)
