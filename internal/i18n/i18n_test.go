package i18n

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var (
	russian  = regexp.MustCompile(`[а-яёА-ЯЁ]`)
	jsCall   = regexp.MustCompile(`\bt\('((?:[^'\\]|\\.)*)'`)
	jsNote   = regexp.MustCompile(`(?m)(^|\s)//.*$`)
	htmlCode = regexp.MustCompile(`(?s)<(script|style)[^>]*>.*?</(script|style)>`)
	htmlAttr = regexp.MustCompile(`(?:placeholder|aria-label)="([^"]*)"`)
	htmlTag  = regexp.MustCompile(`<[^>]*>`)
	slot     = regexp.MustCompile(`\{\d\}`)
	spaces   = regexp.MustCompile(`\s+`)
)

// sources собирает все переводимые строки программ, окна и расширений
// и сообщает о русских строках, которые забыли передать на перевод.
func sources(t *testing.T) map[string]string {
	found := map[string]string{}
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			if slices.Contains([]string{"dist", "tests", "docs", ".git", "genres", "notices"}, d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		add := func(s string) {
			if russian.MatchString(s) {
				found[s] = rel
			}
		}
		switch filepath.Ext(path) {
		case ".go":
			if !strings.HasSuffix(path, "_test.go") && !strings.Contains(path, "i18n") {
				goSources(t, path, rel, add)
			}
		case ".js":
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			code := jsNote.ReplaceAllString(string(raw), "")
			for _, m := range jsCall.FindAllStringSubmatch(code, -1) {
				add(m[1])
			}
			rest := jsCall.ReplaceAllString(code, "")
			if m := russian.FindStringIndex(rest); m != nil && d.Name() != "i18n.js" {
				t.Errorf("%s: строка без перевода: %.80q", rel, rest[m[0]:])
			}
		case ".html":
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			page := htmlCode.ReplaceAllString(string(raw), "")
			for _, m := range htmlAttr.FindAllStringSubmatch(page, -1) {
				add(m[1])
			}
			for _, text := range htmlTag.Split(page, -1) {
				add(spaces.ReplaceAllString(strings.TrimSpace(html.UnescapeString(text)), " "))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func goSources(t *testing.T, path, rel string, add func(string)) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	marked := map[ast.Node]bool{}
	manifest := rel == filepath.Join("tools", "genlocales", "main.go")
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			if f, ok := n.Fun.(*ast.SelectorExpr); ok {
				if x, ok := f.X.(*ast.Ident); ok && x.Name == "i18n" && (f.Sel.Name == "T" || f.Sel.Name == "Error") {
					marked[n.Args[0]] = true
				}
				// Флаги и ошибки служебной команды сборки не переводятся.
				if x, ok := f.X.(*ast.Ident); manifest && ok && (x.Name == "flag" || x.Name == "log") {
					return false
				}
			}
		case *ast.ValueSpec:
			if n.Names[0].Name == "aliases" { // названия колонок CSV
				return false
			}
		case *ast.BasicLit:
			if n.Kind != token.STRING {
				return true
			}
			s, _ := strconv.Unquote(n.Value)
			if russian.MatchString(s) && !marked[n] && !manifest {
				t.Errorf("%s: строка без перевода: %q", fset.Position(n.Pos()), s)
			}
			add(s)
		}
		return true
	})
}

func TestCatalogsComplete(t *testing.T) {
	want := sources(t)
	if len(want) < 200 {
		t.Fatalf("найдено подозрительно мало строк: %d", len(want))
	}
	if out := os.Getenv("SEIF_STRINGS"); out != "" { // список строк для переводчика
		var list []string
		for s := range want {
			list = append(list, strconv.Quote(s))
		}
		slices.Sort(list)
		if err := os.WriteFile(out, []byte(strings.Join(list, "\n")), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, l := range Languages {
		if l.Code == Source {
			continue
		}
		got := Catalog(l.Code)
		for s, where := range want {
			text, ok := got[s]
			if !ok || text == "" {
				t.Errorf("%s: нет перевода %q (%s)", l.Code, s, where)
				continue
			}
			a, b := slot.FindAllString(s, -1), slot.FindAllString(text, -1)
			slices.Sort(a)
			slices.Sort(b)
			if !slices.Equal(a, b) {
				t.Errorf("%s: в переводе %q другие подстановки: %q", l.Code, s, text)
			}
			if strings.HasSuffix(s, "\n") != strings.HasSuffix(text, "\n") || strings.HasSuffix(s, " ") != strings.HasSuffix(text, " ") {
				t.Errorf("%s: перевод %q заканчивается иначе: %q", l.Code, s, text)
			}
			if l.Code != "uk" && russian.MatchString(text) {
				t.Errorf("%s: в переводе остались русские буквы: %q", l.Code, text)
			}
		}
		for s := range got {
			if _, ok := want[s]; !ok {
				t.Errorf("%s: лишний перевод %q", l.Code, s)
			}
		}
	}
}

func TestMatch(t *testing.T) {
	for tag, want := range map[string]string{
		"": "", "ru_RU.UTF-8": "ru", "de-AT": "de", "pt_PT": "pt-BR", "zh_TW.UTF-8": "zh-CN",
		"be_BY.UTF-8": "ru", "C.UTF-8": "en", "ko-KR": "en", "EN": "en", "sr_RS@latin": "en",
	} {
		if got := Match(tag); got != want {
			t.Errorf("Match(%q) = %q, ожидали %q", tag, got, want)
		}
	}
}

func TestSavedChoice(t *testing.T) {
	t.Setenv("SEIF_LANG", "de")
	dir := filepath.Join(t.TempDir(), "new")
	if got := Detect(dir); got != "de" {
		t.Fatalf("без выбора: %q", got)
	}
	if err := Save(dir, "pt-BR"); err != nil {
		t.Fatal(err)
	}
	if got := Detect(dir); got != "pt-BR" {
		t.Fatalf("выбор не запомнился: %q", got)
	}
	if Save(dir, "../x") == nil || Detect(dir) != "pt-BR" {
		t.Fatal("неизвестный язык принят")
	}
	if err := os.WriteFile(filepath.Join(dir, choiceFile), []byte("мусор"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := Detect(dir); got != "de" {
		t.Fatalf("испорченный файл не пропущен: %q", got)
	}
}

func TestErrorTranslatesLate(t *testing.T) {
	defer active.Store(nil)
	inner := Error("база заблокирована")
	err := Error("не сохранено: {0}", inner)
	if err.Error() != "не сохранено: база заблокирована" || !errors.Is(err, inner) {
		t.Fatalf("неверная ошибка: %v", err)
	}
	Use("en-US")
	if Lang() != "en" || russian.MatchString(err.Error()) {
		t.Fatalf("ошибка не переведена: %v", err)
	}
	if got := T("Записей: {0}", "{1}"); !strings.HasSuffix(got, "{1}") {
		t.Fatalf("подставленное значение изменилось: %q", got)
	}
}
