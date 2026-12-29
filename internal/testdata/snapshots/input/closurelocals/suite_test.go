package closurelocals

func describe(name string, body func()) bool { body(); return true }

var _ = describe("list", func() {
	var name string
	describe(name, func() { name = "a" })
})

var _ = describe("show", func() {
	var name int
	describe("b", func() { name++ })
})
