package lib

type (
	Buffer[T any] struct {
		Values []T
	}
)

func NewBuffer[T any]() *Buffer[T] {
	return &Buffer[T]{}
}

func (b *Buffer[T]) Push(v T) {
	b.Values = append(b.Values, v)
}

func (b *Buffer[T]) Clear() {
	b.Values = b.Values[:0]
}

func (b *Buffer[T]) Pop() *T {
	if len(b.Values) == 0 {
		return nil
	}
	v := b.Values[len(b.Values)-1]
	b.Values = b.Values[:len(b.Values)-1]
	return &v
}
