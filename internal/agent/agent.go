// Package agent держит открытую базу в отдельной горутине: выполняет запросы
// по одному, блокирует базу после бездействия и очищает буфер обмена.
// Им пользуются и связь с Chrome (nativehost), и окно (cmd/seifwindow).
package agent

import (
	"time"

	"seif/internal/bridge"
	"seif/internal/clip"
	"seif/internal/i18n"
)

// Agent — запущенная горутина с базой.
type Agent struct {
	reqs chan call
	stop chan struct{}
	done chan struct{}
}

type call struct {
	req   bridge.Request
	reply chan bridge.Response
}

// Start запускает работу с базой dbPath.
func Start(dbPath string, lockAfter, clipFor time.Duration) *Agent {
	a := &Agent{reqs: make(chan call), stop: make(chan struct{}), done: make(chan struct{})}
	go a.run(dbPath, lockAfter, clipFor)
	return a
}

// Do выполняет запрос. Можно вызывать из разных горутин.
func (a *Agent) Do(r bridge.Request) bridge.Response {
	c := call{r, make(chan bridge.Response, 1)}
	select {
	case a.reqs <- c:
		return <-c.reply
	case <-a.done:
		return bridge.Response{ID: r.ID, Error: i18n.T("программа закрывается")}
	}
}

// Close дожидается текущего запроса, очищает буфер обмена и затирает ключ.
// Вызывать один раз.
func (a *Agent) Close() {
	close(a.stop)
	<-a.done
}

func (a *Agent) run(dbPath string, lockAfter, clipFor time.Duration) {
	defer close(a.done)
	var (
		token   clip.Token
		clipEnd <-chan time.Time
	)
	s := &bridge.Session{
		LockAfter: lockAfter,
		Path:      dbPath,
		Copy: func(text string) error {
			t, err := clip.Set(text)
			if err != nil {
				return err
			}
			token, clipEnd = t, time.After(clipFor)
			return nil
		},
	}
	defer s.Lock()
	defer func() { _ = clip.ClearIf(token) }()

	tick := time.NewTicker(max(min(lockAfter/10, 5*time.Second), time.Millisecond))
	defer tick.Stop()
	for {
		select {
		case c := <-a.reqs:
			c.reply <- s.Handle(c.req)
		case <-clipEnd:
			_ = clip.ClearIf(token)
			token, clipEnd = clip.Token{}, nil
		case now := <-tick.C:
			s.LockIfIdle(now)
		case <-a.stop:
			return
		}
	}
}
