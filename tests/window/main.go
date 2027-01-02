//go:build linux || darwin

// Проверяет настоящее окно в Linux и macOS: создаёт временную базу, нажимает
// кнопки на странице и смотрит, что ответила программа. Настоящую базу и
// выбранный язык не трогает.
//
//	go run ./tests/window
//	SEIF_SHOT="import -window root окно.png" go run ./tests/window
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"seif/internal/agent"
	"seif/internal/i18n"
	"seif/internal/webview"
	"seif/internal/window"
)

func init() { runtime.LockOSThread() }

// Каждый шаг выполняется на странице; report вызывает testStep.
const script = `(async () => {
  if (window.testRunning || !document.getElementById('unlock') || document.getElementById('lock').hidden && document.getElementById('vault').hidden) return;
  const $ = (id) => document.getElementById(id);
  if (!$('lock').hidden && !$('path').textContent) return; // страница ещё не знает, есть ли база
  window.testRunning = true;
  const until = async (what, check) => { for (let i = 0; i < 300; i++) { if (check()) return; await new Promise((r) => setTimeout(r, 50)); } throw new Error('не дождались: ' + what); };
  try {
    if (document.documentElement.lang === 'ru') {
      $('pw1').value = $('pw2').value = 'window test pass'; $('open').click();
      await until('пустая база', () => !$('welcome').hidden);
      $('first').click(); await until('форма', () => !$('form').hidden);
      $('title').value = 'GitHub «тест»'; $('username').value = 'dev@example.com'; $('url').value = 'github.com';
      $('generate').click(); await until('новый пароль', () => $('password').value.length === 20);
      $('save').click(); await until('запись', () => !$('view').hidden && $('heading').textContent === 'GitHub «тест»');
      $('copy-password').click(); await until('пароль в буфере', () => $('status').textContent.startsWith('Пароль скопирован'));
      $('visit').click(); await new Promise((r) => setTimeout(r, 300));
      $('open-settings').click(); $('connect').click(); await until('отказ от подключения', () => $('chrome-status').textContent === 'проверка отказа');
      $('settings').close();
      // WebKit растягивал окошки на всю высоту окна, а строки в них разъезжались.
      for (const [id, most] of [['settings', 460], ['about', 300], ['import-dialog', 400]]) {
        $(id).showModal(); await new Promise((r) => setTimeout(r, 300));
        const height = Math.round($(id).getBoundingClientRect().height);
        await testShot(id); $(id).close();
        if (height > most) throw new Error('окошко ' + id + ' растянуто: ' + height + ' px');
      }
      await testShot('ru');
      const s = $('settings-lang'); s.value = 'de'; s.dispatchEvent(new Event('change'));
      return;
    }
    await until('база открыта после смены языка', () => !$('vault').hidden && $('count').textContent.includes('1'));
    await testShot('de');
    await testDone('');
  } catch (e) { await testDone(String(e?.message ?? e)); }
})()`

func main() {
	dir, err := os.MkdirTemp("", "seif-window")
	check(err)
	i18n.Use("ru")
	w, err := webview.New(webview.Options{Title: i18n.T("app.name"), Width: 980, Height: 680, MinWidth: 720, MinHeight: 520})
	check(err)
	db := filepath.Join(dir, "notes.dat")
	a := agent.Start(db, time.Minute, time.Minute)
	check(os.Setenv("SEIF_LANG", "ru"))
	opened, result := "", "окно закрылось раньше времени"
	finish := make(chan struct{})
	check(w.Bind("testShot", func(name string) {
		if cmd := os.Getenv("SEIF_SHOT"); cmd != "" {
			out, err := exec.Command("sh", "-c", cmd, name).CombinedOutput()
			if err != nil {
				fmt.Printf("снимок не получился: %v %s\n", err, out)
			}
		}
	}))
	check(w.Bind("testDone", func(problem string) { result = problem; close(finish) }))
	host := window.Host{Agent: a, Version: "1.2.3", Settings: dir,
		Open:   func(address string) { opened = address },
		Chrome: func() (string, error) { return "", errors.New("проверка отказа") }}
	check(host.Serve(w))

	go func() {
		limit := time.After(time.Minute)
		for {
			select {
			case <-finish:
			case <-limit:
				result = "страница не ответила за минуту"
			case <-time.After(300 * time.Millisecond):
				w.Dispatch(func() { w.Eval(script) })
				continue
			}
			p, _ := os.FindProcess(os.Getpid())
			check(p.Signal(os.Interrupt)) // заодно проверяет выход по сигналу
			return
		}
	}()
	w.Run(func() {
		a.Close()
		st, err := os.Stat(db)
		switch {
		case result == "" && (err != nil || st.Size() < 300):
			result = "база не записана"
		case result == "" && opened != "https://github.com":
			result = "открыт не тот адрес: " + opened
		case result == "" && i18n.Detect(dir) != "de":
			result = "язык не запомнился"
		}
		os.RemoveAll(dir)
		if result != "" {
			fmt.Println("НЕ ПРОШЛО:", result)
			os.Exit(1)
		}
		fmt.Println("ok  окно: база, запись, буфер обмена, адрес, настройки, смена языка, выход")
	})
}

func check(err error) {
	if err != nil {
		fmt.Println("НЕ ПРОШЛО:", err)
		os.Exit(1)
	}
}
