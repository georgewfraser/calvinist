package txns

import "testing"

func TestHello(t *testing.T) {
	src := `print(msg)`
	globals := map[string]interface{}{
		"msg": "Hello, world!",
	}
	Lua(src, globals)
	t.Fail()
}
