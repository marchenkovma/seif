package nativehost

import (
	"bytes"
	"testing"
)

// Любые байты вместо запроса от Chrome: программа не падает.
func FuzzRead(f *testing.F) {
	f.Add([]byte("\x0f\x00\x00\x00{\"op\":\"status\"}"))
	f.Add([]byte("\xff\xff\xff\xff"))
	f.Add([]byte("\x02\x00\x00\x00[]"))
	f.Fuzz(func(t *testing.T, raw []byte) {
		in := bytes.NewReader(raw)
		for {
			if _, err := read(in); err != nil {
				return
			}
		}
	})
}
