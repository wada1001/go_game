package lib

type (
	InstanceID uint
)

func (i InstanceID) Next() InstanceID {
	return i + 1
}
