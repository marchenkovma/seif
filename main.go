// Сейф — консольный менеджер паролей с зашифрованной базой в одном файле.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"

	"seif/internal/coninput"
	"seif/internal/i18n"
	"seif/internal/importer"
	"seif/internal/nativehost"
	"seif/internal/tui"
	"seif/internal/vault"
)

var version = "dev"

func main() {
	i18n.Use(i18n.Detect(filepath.Dir(vault.DefaultPath())))
	// Chrome запускает программу с адресом расширения в первом аргументе.
	if len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "chrome-extension://") {
		if err := nativehost.Run(os.Args[1], vault.DefaultPath(), os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, i18n.T("Ошибка: {0}", err))
			os.Exit(1)
		}
		return
	}

	path := flag.String("f", vault.DefaultPath(), i18n.T("Файл базы"))
	lockAfter := flag.Duration("lock", 5*time.Minute, i18n.T("автоблокировка после бездействия, 0 — не блокировать"))
	clipFor := flag.Duration("clip", 20*time.Second, i18n.T("через сколько очищать буфер обмена (не меньше 5s)"))
	lang := flag.String("lang", "", i18n.T("язык: en, ru, de и другие"))
	flag.Usage = usage
	flag.Parse()
	i18n.Use(*lang)
	*clipFor = max(*clipFor, 5*time.Second)

	var err error
	switch args := flag.Args(); {
	case len(args) == 0:
		err = runTUI(tui.Config{Path: *path, LockAfter: *lockAfter, ClipFor: *clipFor})
	case args[0] == "import" && len(args) == 2:
		err = runImport(*path, args[1])
	case args[0] == "passwd" && len(args) == 1:
		err = runPasswd(*path)
	case args[0] == "version" && len(args) == 1:
		fmt.Println("seif", version)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, i18n.T("Ошибка: {0}", err))
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, i18n.T(`Сейф — менеджер паролей.

Запуск:
  seif [флаги]                  открыть базу (если её нет — создать)
  seif [флаги] import файл.csv  перенести пароли из CSV в базу
  seif [флаги] passwd           сменить мастер-пароль
  seif version                  показать версию

Флаги пишутся до команды:
`))
	flag.PrintDefaults()
}

func runTUI(cfg tui.Config) error {
	m := tui.New(cfg)
	opts := []tea.ProgramOption{tea.WithAltScreen()}

	// В Windows клавиатуру читает сам Сейф (см. internal/coninput):
	// так работают Ctrl-сочетания в русской раскладке.
	in, err := coninput.Open()
	if err == nil {
		defer in.Close()
		opts = append(opts, tea.WithInput(nil))
	}
	p := tea.NewProgram(m, opts...)
	if in != nil {
		in.Start(p.Send)
	}

	_, err = p.Run()
	m.Shutdown() // на случай аварийного выхода: очистить буфер и затереть ключ
	return err
}

func runImport(path, csvPath string) error {
	f, err := os.Open(csvPath)
	if err != nil {
		return err
	}
	res, err := importer.ParseCSV(f)
	f.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", csvPath, err)
	}
	fmt.Fprint(os.Stderr, i18n.T("В файле {0} найдено записей: {1}\n", csvPath, len(res.Entries)))

	var (
		s *vault.Store
		d *vault.Data
	)
	if vault.Exists(path) {
		pw, err := readPassword(i18n.T("Мастер-пароль") + ": ")
		if err != nil {
			return err
		}
		s, d, err = vault.Open(path, pw)
		clear(pw)
		if err != nil {
			return err
		}
	} else {
		fmt.Fprint(os.Stderr, i18n.T("Базы {0} ещё нет, создаю новую.\n", path))
		pw, err := readNewMaster()
		if err != nil {
			return err
		}
		s, d, err = vault.Create(path, pw, vault.DefaultKDF)
		clear(pw)
		if err != nil {
			return err
		}
	}
	defer s.Close()

	added, dup, warnings := importer.Merge(d, res.Entries)
	if added > 0 {
		if err := s.Save(d); err != nil {
			return err
		}
	}
	for _, w := range append(res.Warnings, warnings...) {
		fmt.Fprintln(os.Stderr, i18n.T("  внимание: {0}", w))
	}
	fmt.Fprint(os.Stderr, i18n.T("Готово: добавлено {0}, пропущено повторов {1}. Всего в базе: {2}.\n", added, dup, len(d.Entries)))
	fmt.Fprint(os.Stderr, i18n.T("\nТеперь удалите {0} и другие незашифрованные файлы с паролями: пока они лежат на диске, от шифрования мало толку.\n", csvPath))
	return nil
}

func runPasswd(path string) error {
	pw, err := readPassword(i18n.T("Текущий мастер-пароль") + ": ")
	if err != nil {
		return err
	}
	s, d, err := vault.Open(path, pw)
	clear(pw)
	if err != nil {
		return err
	}
	defer s.Close()
	np, err := readNewMaster()
	if err != nil {
		return err
	}
	defer clear(np)
	if err := s.ChangeMaster(np, d); err != nil {
		return err
	}
	fmt.Fprint(os.Stderr, i18n.T("Мастер-пароль изменён.\nПредыдущая версия базы ({0}.bak) открывается старым паролем.\nЕсли старый пароль мог кто-то узнать, удалите этот файл.\n", path))
	return nil
}

func readPassword(prompt string) ([]byte, error) {
	fmt.Fprint(os.Stderr, prompt)
	pw, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return nil, i18n.Error("не удалось прочитать пароль: {0}", err)
	}
	return pw, nil
}

func readNewMaster() ([]byte, error) {
	for range 3 {
		a, err := readPassword(i18n.T("Новый мастер-пароль") + ": ")
		if err != nil {
			return nil, err
		}
		if utf8.RuneCount(a) < vault.MinMasterLen {
			clear(a)
			fmt.Fprintln(os.Stderr, i18n.T("Нужно не меньше {0} символов. Удобно взять 4–5 случайных слов.", vault.MinMasterLen))
			continue
		}
		b, err := readPassword(i18n.T("Ещё раз") + ": ")
		if err != nil {
			clear(a)
			return nil, err
		}
		same := string(a) == string(b)
		clear(b)
		if same {
			return a, nil
		}
		clear(a)
		fmt.Fprintln(os.Stderr, i18n.T("Пароли не совпадают, попробуйте ещё раз."))
	}
	return nil, i18n.Error("мастер-пароль не задан")
}
