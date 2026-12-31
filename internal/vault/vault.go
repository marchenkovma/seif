// Package vault хранит записи в одном зашифрованном файле.
//
// Формат файла (числа в порядке big-endian):
//
//	magic    "SEIF"                       4 байта
//	version  1                            1
//	time     проходы Argon2id             4
//	memory   память Argon2id, КиБ         4
//	threads  потоки Argon2id              1
//	salt     соль для Argon2id            16
//	nonce    nonce для AES-GCM            12
//	data     зашифрованный JSON + тег GCM остальное
//
// Ключ получается из мастер-пароля через Argon2id, данные шифруются
// AES-256-GCM. Заголовок (первые 42 байта) участвует в проверке GCM как
// связанные данные (AAD), поэтому подменить в нём что-либо незаметно нельзя.
// Соль меняется при смене мастер-пароля, nonce — при каждом сохранении.
package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"golang.org/x/crypto/argon2"

	"seif/internal/i18n"
)

const (
	magic         = "SEIF"
	formatVersion = 1
	saltLen       = 16
	nonceLen      = 12
	keyLen        = 32
	tagLen        = 16
	headerLen     = len(magic) + 1 + 4 + 4 + 1 + saltLen + nonceLen
)

// KDFParams — параметры Argon2id.
type KDFParams struct {
	Time      uint32 // число проходов
	MemoryKiB uint32 // память в КиБ
	Threads   uint8  // число потоков
}

// DefaultKDF — параметры для новых баз: 256 МиБ памяти, 3 прохода, 4 потока.
// Это вчетверо больше памяти, чем в минимальной рекомендации RFC 9106
// (64 МиБ): на современном компьютере ключ считается за 0,2–1 с, а каждая
// попытка подобрать пароль к украденному файлу стоит столько же.
// Параметры записываются в файл, так что их можно менять без потери старых баз.
var DefaultKDF = KDFParams{Time: 3, MemoryKiB: 256 * 1024, Threads: 4}

var errParams = i18n.Error("файл базы повреждён: недопустимые параметры ключа")

// Пределы не дают подделанному файлу заставить программу съесть всю память
// или считать ключ часами.
func (p KDFParams) validate() error {
	switch {
	case p.Time < 1 || p.Time > 64:
		return errParams
	case p.MemoryKiB < 8*1024 || p.MemoryKiB > 2*1024*1024:
		return errParams
	case p.Threads < 1 || p.Threads > 64:
		return errParams
	}
	return nil
}

var (
	// ErrWrongPassword возвращается, когда расшифровать файл не удалось.
	// AES-GCM не позволяет отличить неверный пароль от испорченного файла.
	ErrWrongPassword = i18n.Error("неверный мастер-пароль или файл повреждён")
	// ErrNotVault — файл не похож на базу Сейфа.
	ErrNotVault = i18n.Error("Это не файл базы Сейфа")
	// ErrExists — при создании базы файл уже существует.
	ErrExists = i18n.Error("файл базы уже существует")
	// ErrClosed — хранилище уже закрыто (заблокировано).
	ErrClosed = i18n.Error("база заблокирована")
	// ErrChanged — файл после открытия изменила другая программа.
	ErrChanged = i18n.Error("файл базы изменила другая программа, откройте базу заново")
	// ErrNoPath — база открыта из памяти и доступна только для чтения.
	ErrNoPath = i18n.Error("база открыта только для чтения")
)

// Store — открытая база: путь к файлу и ключ шифрования.
type Store struct {
	path   string
	params KDFParams
	salt   []byte
	key    []byte

	// Каким файл был, когда мы его последний раз читали или писали.
	seen [sha256.Size]byte
	stat os.FileInfo
}

const fileName = "notes.dat"

// DefaultPath — где лежит база, если путь не указан.
//
// База остаётся рядом с программой, если она там уже есть или рядом лежит
// файл portable (переносная версия). Иначе она в папке данных пользователя:
// папку установленной программы обновляет и удаляет установщик.
func DefaultPath() string {
	exe, err := os.Executable()
	if err != nil {
		return defaultPath("", dataDir())
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	return defaultPath(filepath.Dir(exe), dataDir())
}

func defaultPath(exeDir, dataDir string) string {
	near := filepath.Join(exeDir, fileName)
	if dataDir == "" || Exists(near) || Exists(filepath.Join(exeDir, "portable")) {
		return near
	}
	return filepath.Join(dataDir, fileName)
}

// dataDir — папка данных пользователя для Сейфа, "" — если её не узнать.
func dataDir() string {
	if runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
			return filepath.Join(dir, "seif")
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		return filepath.Join(home, ".local", "share", "seif")
	}
	dir, err := os.UserConfigDir() // %AppData% или ~/Library/Application Support
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "Seif")
}

// Exists сообщает, есть ли файл по этому пути.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Create создаёт новую пустую базу. Если файл уже есть, возвращает ErrExists.
func Create(path string, master []byte, p KDFParams) (*Store, *Data, error) {
	if Exists(path) {
		return nil, nil, ErrExists
	}
	s, d, err := New(master, p)
	if err != nil {
		return nil, nil, err
	}
	s.path = path
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		s.Close()
		return nil, nil, err
	}
	if err := s.Save(d); err != nil {
		s.Close()
		return nil, nil, err
	}
	return s, d, nil
}

// New создаёт пустую базу в памяти. Пути к файлу у неё нет: содержимое
// файла возвращает Encrypt, а записывает его вызывающий.
func New(master []byte, p KDFParams) (*Store, *Data, error) {
	if err := p.validate(); err != nil {
		return nil, nil, err
	}
	salt, err := randomBytes(saltLen)
	if err != nil {
		return nil, nil, err
	}
	return &Store{params: p, salt: salt, key: deriveKey(master, salt, p)}, &Data{Entries: []Entry{}}, nil
}

// Open читает и расшифровывает базу.
func Open(path string, master []byte) (*Store, *Data, error) {
	stat, raw, err := readFile(path)
	if err != nil {
		return nil, nil, err
	}
	s, d, err := OpenBytes(raw, master)
	if err != nil {
		return nil, nil, err
	}
	s.path, s.stat, s.seen = path, stat, sha256.Sum256(raw)
	return s, d, nil
}

// OpenBytes расшифровывает базу, уже прочитанную в память. Пути к файлу у неё
// нет, поэтому Save возвращает ErrNoPath.
func OpenBytes(raw, master []byte) (*Store, *Data, error) {
	p, salt, nonce, err := parseHeader(raw)
	if err != nil {
		return nil, nil, err
	}
	key := deriveKey(master, salt, p)
	d, err := decrypt(raw, nonce, key)
	if err != nil {
		clear(key)
		return nil, nil, err
	}
	return &Store{params: p, salt: salt, key: key}, d, nil
}

func decrypt(raw, nonce, key []byte) (*Data, error) {
	aead, err := newAEAD(key)
	if err != nil {
		return nil, err
	}
	plain, err := aead.Open(nil, nonce, raw[headerLen:], raw[:headerLen])
	if err != nil {
		return nil, ErrWrongPassword
	}
	defer clear(plain)

	var d Data
	if err := json.Unmarshal(plain, &d); err != nil {
		return nil, i18n.Error("данные базы повреждены: {0}", err)
	}
	if d.Entries == nil {
		d.Entries = []Entry{}
	}
	return &d, nil
}

// Reload перечитывает базу, если файл изменила другая программа (например,
// запись добавили из браузера). Если файл прежний, возвращает nil.
// ErrWrongPassword означает, что у базы сменился мастер-пароль.
func (s *Store) Reload() (*Data, error) {
	if s.key == nil {
		return nil, ErrClosed
	}
	if st, err := os.Stat(s.path); err != nil {
		return nil, err
	} else if sameStat(st, s.stat) {
		return nil, nil
	}
	stat, raw, err := readFile(s.path)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(raw)
	if sum == s.seen {
		s.stat = stat
		return nil, nil
	}
	_, _, nonce, err := parseHeader(raw)
	if err != nil {
		return nil, err
	}
	d, err := decrypt(raw, nonce, s.key)
	if err != nil {
		return nil, err
	}
	s.stat, s.seen = stat, sum
	return d, nil
}

func sameStat(a, b os.FileInfo) bool {
	return a != nil && b != nil && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

// readFile возвращает содержимое и сведения о файле, взятые до чтения:
// если файл сменят посередине, следующий Reload это заметит.
func readFile(path string) (os.FileInfo, []byte, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, nil, err
	}
	raw, err := os.ReadFile(path)
	return st, raw, err
}

// Path возвращает путь к файлу базы.
func (s *Store) Path() string { return s.path }

// Save шифрует данные с новым nonce и атомарно записывает файл.
// Предыдущая версия файла сохраняется рядом с расширением .bak.
// Если файл тем временем изменила другая программа, возвращает ErrChanged.
func (s *Store) Save(d *Data) error {
	if s.key == nil {
		return ErrClosed
	}
	if s.path == "" {
		return ErrNoPath
	}
	out, err := s.Encrypt(d)
	if err != nil {
		return err
	}
	old, err := os.ReadFile(s.path)
	switch {
	case err == nil:
		if sha256.Sum256(old) != s.seen {
			return ErrChanged
		}
		if err := writeAtomic(s.path+".bak", old); err != nil {
			return i18n.Error("резервная копия: {0}", err)
		}
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	if err := writeAtomic(s.path, out); err != nil {
		return err
	}
	s.seen = sha256.Sum256(out)
	s.stat, _ = os.Stat(s.path) // при ошибке Reload просто перечитает файл
	return nil
}

// Encrypt возвращает новое содержимое файла базы, зашифрованное с новым nonce.
func (s *Store) Encrypt(d *Data) ([]byte, error) {
	if s.key == nil {
		return nil, ErrClosed
	}
	plain, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	defer clear(plain)

	nonce, err := randomBytes(nonceLen)
	if err != nil {
		return nil, err
	}
	aead, err := newAEAD(s.key)
	if err != nil {
		return nil, err
	}
	header := s.header(nonce)
	out := make([]byte, 0, len(header)+len(plain)+tagLen)
	out = append(out, header...)
	return aead.Seal(out, nonce, plain, header), nil
}

// ChangeMaster меняет мастер-пароль: новая соль, новый ключ, пересохранение.
func (s *Store) ChangeMaster(newMaster []byte, d *Data) error {
	if s.key == nil {
		return ErrClosed
	}
	salt, err := randomBytes(saltLen)
	if err != nil {
		return err
	}
	oldSalt, oldKey, oldParams := s.salt, s.key, s.params
	s.params = DefaultKDF
	s.salt = salt
	s.key = deriveKey(newMaster, salt, s.params)
	if err := s.Save(d); err != nil {
		clear(s.key)
		s.salt, s.key, s.params = oldSalt, oldKey, oldParams
		return err
	}
	clear(oldKey)
	return nil
}

// Close затирает ключ. После этого Save возвращает ErrClosed.
// В Go нельзя гарантировать, что копий ключа не осталось в памяти,
// поэтому это мера «по возможности».
func (s *Store) Close() {
	if s == nil {
		return
	}
	clear(s.key)
	s.key = nil
}

func (s *Store) header(nonce []byte) []byte {
	h := make([]byte, 0, headerLen)
	h = append(h, magic...)
	h = append(h, formatVersion)
	h = binary.BigEndian.AppendUint32(h, s.params.Time)
	h = binary.BigEndian.AppendUint32(h, s.params.MemoryKiB)
	h = append(h, s.params.Threads)
	h = append(h, s.salt...)
	h = append(h, nonce...)
	return h
}

func parseHeader(raw []byte) (p KDFParams, salt, nonce []byte, err error) {
	if len(raw) < headerLen+tagLen || string(raw[:len(magic)]) != magic {
		return p, nil, nil, ErrNotVault
	}
	off := len(magic)
	if v := raw[off]; v != formatVersion {
		return p, nil, nil, i18n.Error("версия файла {0} не поддерживается этой программой", v)
	}
	off++
	p.Time = binary.BigEndian.Uint32(raw[off:])
	off += 4
	p.MemoryKiB = binary.BigEndian.Uint32(raw[off:])
	off += 4
	p.Threads = raw[off]
	off++
	if err := p.validate(); err != nil {
		return p, nil, nil, err
	}
	salt = append([]byte(nil), raw[off:off+saltLen]...)
	off += saltLen
	nonce = append([]byte(nil), raw[off:off+nonceLen]...)
	return p, salt, nonce, nil
}

func deriveKey(master, salt []byte, p KDFParams) []byte {
	return argon2.IDKey(master, salt, p.Time, p.MemoryKiB, p.Threads, keyLen)
}

func newAEAD(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func randomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return nil, fmt.Errorf("random number generator: %w", err)
	}
	return b, nil
}

// writeAtomic пишет во временный файл рядом и подменяет им целевой,
// чтобы сбой посреди записи не оставил испорченную базу.
func writeAtomic(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	done := false
	defer func() {
		if !done {
			f.Close()
			os.Remove(tmp)
		}
	}()
	if err := f.Chmod(0o600); err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := renameRetry(tmp, path); err != nil {
		return err
	}
	done = true
	return nil
}

// renameRetry повторяет переименование в течение секунды: в Windows антивирус
// или служба индексирования могут ненадолго держать только что записанный файл.
func renameRetry(from, to string) error {
	var err error
	for range 20 {
		if err = os.Rename(from, to); err == nil {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return err
}

// MinMasterLen — минимальная длина нового мастер-пароля в символах.
// Удобно взять 4–5 случайных слов: такой пароль и длинный, и запоминается.
const MinMasterLen = 12
