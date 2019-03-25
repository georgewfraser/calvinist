package txns

import "testing"

func TestHello(t *testing.T) {
	src := `
	Test["A"] = "B"
	print(Test["Foo"])`
	Lua(src, "Test")
	t.Fail()
}
