// Package nativehost отвечает расширению Chrome по протоколу Native Messaging:
// 4 байта длины (little-endian) и JSON через стандартный ввод и вывод.
// Сеть, реестр и другие программы не используются; Chrome сам запускает
// seif.exe и закрывает ввод, когда расширение отключается.
package nativehost

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"seif/internal/agent"
	"seif/internal/bridge"
)

// Origin — единственное расширение, которому отвечает программа.
// Идентификатор задан ключом в extension/manifest.json.
const Origin = "chrome-extension://gmmcfifckelcfdcngcamkcjehdhcecof/"

const (
	maxRequest = 8 * 1024 * 1024 // импорт CSV до 5 МиБ в base64
	lockAfter  = 5 * time.Minute
	clipFor    = 20 * time.Second
)

// Run обслуживает расширение, пока Chrome не закроет ввод.
func Run(origin, dbPath string, in io.Reader, out io.Writer) error {
	if origin != Origin {
		return fmt.Errorf("unknown extension: %s", origin)
	}
	return serve(dbPath, in, out, lockAfter, clipFor)
}

func serve(dbPath string, in io.Reader, out io.Writer, lockAfter, clipFor time.Duration) error {
	a := agent.Start(dbPath, lockAfter, clipFor)
	defer a.Close()
	for {
		r, err := read(in)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := write(out, a.Do(r)); err != nil {
			return err
		}
	}
}

func read(in io.Reader) (r bridge.Request, err error) {
	var n uint32
	if err := binary.Read(in, binary.LittleEndian, &n); err != nil {
		return r, err
	}
	if n > maxRequest {
		return r, fmt.Errorf("request too large: %d", n)
	}
	buf := make([]byte, n)
	defer clear(buf)
	if _, err := io.ReadFull(in, buf); err != nil {
		return r, err
	}
	return r, json.Unmarshal(buf, &r)
}

func write(out io.Writer, r bridge.Response) error {
	body, err := json.Marshal(r) // #nosec G117 -- пароль отдаётся расширению по действию пользователя
	if err != nil {
		return err
	}
	msg := binary.LittleEndian.AppendUint32(make([]byte, 0, 4+len(body)), uint32(len(body))) // #nosec G115 -- ответ ограничен maxItems
	msg = append(msg, body...)
	defer clear(msg)
	defer clear(body)
	_, err = out.Write(msg)
	return err
}
