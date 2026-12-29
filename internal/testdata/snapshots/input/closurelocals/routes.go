package closurelocals

import "fmt"

// Each closure has its own w, args and count. None of them is visible outside
// of its closure, so they must not share a symbol.
var routes = map[string]func(w fmt.Stringer, args ...string) error{
	"/list": func(w fmt.Stringer, args ...string) error {
		var count = len(args)
		fmt.Println(w, count)
		return nil
	},
	"/show": func(w fmt.Stringer, args ...string) error {
		var count = w.String()
		fmt.Println(args, count)
		return nil
	},
}

// The field of the returned struct is used in result.go.
var result = func(n int) struct{ Total int } {
	return struct{ Total int }{Total: n}
}
