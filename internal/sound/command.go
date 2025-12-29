package sound

type (
	SoundID  uint
	PlayType uint

	CommandBuffer []Command

	Command struct {
		ID   SoundID
		Type PlayType
	}

	Sound struct {
	}
)

const (
	PlayTypeSe PlayType = iota
	PlayTypeBgm
)
