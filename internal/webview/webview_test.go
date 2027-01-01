//go:build linux || darwin

package webview

import (
	"errors"
	"testing"
)

func TestCall(t *testing.T) {
	var c calls
	got := ""
	_ = c.bind("save", func(a string, n int) error {
		got = a
		if n == 0 {
			return errors.New(`нельзя "так"`)
		}
		return nil
	})
	_ = c.bind("path", func() (string, error) { return "/x", nil })
	for message, want := range map[string]string{
		`{"id":1,"method":"save","params":["</script>",2]}`: `window.seifDone?.(1,true,null)`,
		`{"id":2,"method":"save","params":["x",0]}`:         `window.seifDone?.(2,false,"нельзя \"так\"")`,
		`{"id":3,"method":"path","params":[]}`:              `window.seifDone?.(3,true,"/x")`,
		`{"id":4,"method":"save","params":["x"]}`:           `window.seifDone?.(4,false,"unknown call")`,
		`{"id":5,"method":"rm","params":[]}`:                `window.seifDone?.(5,false,"unknown call")`,
		`not json`:                                          ``,
	} {
		if text := c.call(message); text != want {
			t.Errorf("%s: %s, ожидали %s", message, text, want)
		}
	}
	if got == "" {
		t.Fatal("функция не вызвана")
	}
}
