package nativehost

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"path/filepath"
	"testing"
	"time"

	"seif/internal/bridge"
	"seif/internal/vault"
)

func TestRejectsOtherExtension(t *testing.T) {
	if err := Run("chrome-extension://aaaa/", "x", bytes.NewReader(nil), io.Discard); err == nil {
		t.Fatal("чужое расширение принято")
	}
}

func TestRejectsHugeRequest(t *testing.T) {
	in := bytes.NewReader([]byte{0xff, 0xff, 0xff, 0x7f})
	if err := serve("x", in, io.Discard, time.Minute, time.Minute); err == nil {
		t.Fatal("огромный запрос принят")
	}
}

func TestServe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.dat")
	if _, _, err := vault.Create(path, []byte("мастер"), vault.KDFParams{Time: 1, MemoryKiB: 8192, Threads: 1}); err != nil {
		t.Fatal(err)
	}
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	done := make(chan error, 1)
	go func() { done <- serve(path, inR, outW, 300*time.Millisecond, time.Minute) }()

	call := func(r bridge.Request) (out bridge.Response) {
		t.Helper()
		body, _ := json.Marshal(r)
		inW.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(body))))
		inW.Write(body)
		var n uint32
		if err := binary.Read(outR, binary.LittleEndian, &n); err != nil {
			t.Fatal(err)
		}
		buf := make([]byte, n)
		io.ReadFull(outR, buf)
		if err := json.Unmarshal(buf, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	if r := call(bridge.Request{ID: 1, Op: "unlock", Password: "мастер"}); !r.Unlocked || r.ID != 1 {
		t.Fatalf("%+v", r)
	}
	time.Sleep(600 * time.Millisecond)
	if r := call(bridge.Request{ID: 2, Op: "status"}); r.Unlocked {
		t.Fatal("автоблокировка не сработала")
	}
	inW.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
