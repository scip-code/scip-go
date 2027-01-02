package deplib

type Opts struct {
	Name string
	Help string
}

type Pair[T any] struct {
	Left, Right T
}
