"""Снимает исходник ролика на виртуальном экране и записывает движения курсора.

Выход: seif.mp4 (без курсора), seif.mp4.cursor.json и seif.recordly для Recordly,
notes.json — подписи для captions.py.
Запускается в контейнере из run.sh.
"""
import base64, ctypes, json, os, re, signal, struct, subprocess, sys, time

LANG, OUT = sys.argv[1], '/out'
STILLS = len(sys.argv) > 2  # сохранить снимок после каждого шага
RU = LANG == 'ru'
W, H, K = 1120, 700, 2  # размер экрана в точках и масштаб
MASTER = 'demo master password'
ORIGIN = 'chrome-extension://baogiofdhfdpegpjfaoehlgcpcijlnbj/'

x, xt = ctypes.CDLL('libX11.so.6'), ctypes.CDLL('libXtst.so.6')
x.XOpenDisplay.restype = ctypes.c_void_p
d = ctypes.c_void_p(x.XOpenDisplay(None))


class Scene:
    def __init__(self):
        self.x, self.y = W / 2, H * .7
        self.samples, self.zooms, self.notes, self.t0, self.n = [], [], [], None, 0
        self.kind = 'arrow'
        self.place()

    def place(self):
        xt.XTestFakeMotionEvent(d, -1, round(self.x * K), round(self.y * K), 0)
        x.XFlush(d)

    def ms(self):
        return round((time.time() - self.t0) * 1000)

    def sample(self, kind='move', **more):
        if self.t0:
            self.samples.append(dict(timeMs=self.ms(), cx=self.x / W, cy=self.y / H, interactionType=kind, cursorType=self.kind, **more))

    def wait(self, seconds):
        end = time.time() + seconds
        while time.time() < end:
            self.sample()
            time.sleep(1 / 30)

    def move(self, tx, ty, kind='pointer', seconds=None):
        sx, sy = self.x, self.y
        far = ((tx - sx) ** 2 + (ty - sy) ** 2) ** .5
        seconds = seconds or .45 + far / 1500
        start = time.time()
        self.kind = 'arrow'
        while True:
            p = min(1, (time.time() - start) / seconds)
            e = p * p * p * (p * (6 * p - 15) + 10)
            self.x, self.y = sx + (tx - sx) * e, sy + (ty - sy) * e - 14 * far / 400 * 4 * e * (1 - e)
            self.place()
            self.sample()
            if p == 1:
                break
            time.sleep(1 / 60)
        self.kind = kind
        self.wait(.18)

    def click(self, tx, ty, kind='pointer'):
        self.move(tx, ty, kind)
        xt.XTestFakeButtonEvent(d, 1, 1, 0); x.XFlush(d)
        self.sample('click')
        time.sleep(.07)
        xt.XTestFakeButtonEvent(d, 1, 0, 0); x.XFlush(d)
        self.sample('mouseup')
        self.wait(.25)

    def type(self, text, delay=70):
        for c in text:
            subprocess.run(['xdotool', 'type', '--delay', '0', c], check=True)
            self.wait(delay / 1000)

    def key(self, *keys):
        subprocess.run(['xdotool', 'key', *keys], check=True)
        self.wait(.2)

    def zoom(self, cx, cy, depth=2):
        """Наезд начинается сейчас и длится до unzoom."""
        self.unzoom()
        self.zooms.append(dict(id=f'zoom-{len(self.zooms) + 1}', startMs=self.ms(), endMs=None, depth=depth, focus=dict(cx=cx / W, cy=cy / H), mode='manual', focusSpace='source'))

    def unzoom(self):
        if self.zooms and self.zooms[-1]['endMs'] is None:
            self.zooms[-1]['endMs'] = self.ms()

    def note(self, ru, en):
        if self.notes and self.notes[-1]['endMs'] is None:
            self.notes[-1]['endMs'] = self.ms() - 150
        if ru:
            self.notes.append(dict(startMs=self.ms(), endMs=None, text=ru if RU else en))

    def still(self, name):
        if STILLS:
            self.n += 1
            subprocess.run(['import', '-window', 'root', f'{OUT}/still-{self.n:02}-{name}.png'])


def ask(**r):
    data = json.dumps(dict(id=1, **r)).encode()
    return data if r is None else struct.pack('<I', len(data)) + data


def prepare():
    csv = open('/tmp/demo.csv', 'rb').read()
    p = subprocess.run(['/app/seif', ORIGIN], input=ask(op='create', password=MASTER) + ask(op='import', csv=base64.b64encode(csv).decode()), stdout=subprocess.PIPE, check=True)
    assert b'"added":7' in p.stdout, p.stdout


def browser(profile, *args):
    return subprocess.Popen(['/chromium/chrome', f'--user-data-dir=/tmp/{profile}', '--no-sandbox', '--test-type', '--disable-infobars', '--no-first-run', '--no-default-browser-check', '--disable-gpu', '--password-store=basic',
                             '--disable-features=Translate,PasswordManagerOnboarding', '--ozone-platform=x11', f'--lang={LANG}', f'--force-device-scale-factor={K}', f'--window-size={W * K},{H * K}', '--window-position=0,0', *args],
                            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)


def main():
    prepare()
    end = browser('end', '--kiosk', '--app=file:///tmp/end.html')
    time.sleep(3)
    prof = '/tmp/chrome'
    os.makedirs(prof + '/NativeMessagingHosts', exist_ok=True)
    os.makedirs(prof + '/Default', exist_ok=True)
    json.dump({'credentials_enable_service': False, 'profile': {'password_manager_enabled': False}}, open(prof + '/Default/Preferences', 'w'))
    json.dump({'name': 'by.seif.host', 'description': 'Seif', 'path': '/app/seif', 'type': 'stdio', 'allowed_origins': [ORIGIN]}, open(prof + '/NativeMessagingHosts/by.seif.host.json', 'w'))
    chrome = browser('chrome', '--disable-extensions-except=/extension', '--load-extension=/extension', '--host-resolver-rules=MAP shop.example.com:443 127.0.0.1:8443',
                     '--ignore-certificate-errors-spki-list=' + open('/tmp/spki').read().strip(), 'https://shop.example.com/login')
    time.sleep(6)
    seif = subprocess.Popen(['/app/seif-window', '-lang', LANG], env=dict(os.environ, GDK_SCALE=str(K)), stderr=subprocess.DEVNULL)
    time.sleep(4)

    s = Scene()
    film = subprocess.Popen(['ffmpeg', '-hide_banner', '-y', '-f', 'x11grab', '-draw_mouse', '0', '-framerate', '30', '-video_size', f'{W * K}x{H * K}', '-i', os.environ['DISPLAY'],
                             '-c:v', 'libx264', '-preset', 'ultrafast', '-crf', '14', '-pix_fmt', 'yuv420p', '-g', '30', f'{OUT}/seif.mp4'], stdin=subprocess.PIPE, stderr=subprocess.PIPE)
    log = b''
    while not (m := re.search(rb'start: (\d+\.\d+)', log)):
        log += film.stderr.read1(4096)
    s.t0 = float(m[1])
    os.set_blocking(film.stderr.fileno(), True)
    import threading
    threading.Thread(target=lambda: film.stderr.read(), daemon=True).start()
    try:
        play(s, seif, chrome)
    finally:
        s.note(None, None)
        s.unzoom()
        film.stdin.write(b'q'); film.stdin.flush(); film.wait(30)
        length = s.ms()
    save(s, length)
    for p in (end, chrome, seif):
        p.poll() is None and p.send_signal(signal.SIGTERM)


def play(s, seif, chrome):
    # --- окно ---
    s.note('Все пароли — в одном зашифрованном файле на вашем компьютере', 'All your passwords in one encrypted file on your computer')
    s.wait(1.2)
    s.zoom(W / 2, H * .46)
    s.click(W / 2 - 60, 335, 'text'); s.still('lock')
    s.type(MASTER, 45); s.key('Return')
    s.wait(.6); s.unzoom(); s.wait(1.6); s.still('list')
    s.note('Папки, список и запись — на одном экране', 'Folders, list and entry on one screen')
    s.click(300, 141); s.wait(.9); s.still('entry')
    s.zoom(772, 200)
    s.note('Пароль скрыт, копируется одной кнопкой', 'Hidden by default, copied with one click')
    s.click(*PEEK); s.wait(1.2); s.click(*PEEK); s.click(*COPY); s.wait(.9); s.still('copied')
    s.unzoom(); s.move(560, 560, 'arrow'); s.note('Буфер обмена очистится сам через 20 секунд', 'The clipboard is cleared after 20 seconds'); s.zoom(230, 640); s.wait(2.2); s.unzoom()
    s.note('Поиск по названию, логину, адресу и папке', 'Search by title, username, address or folder')
    s.click(300, 28, 'text'); s.type('fig', 160); s.wait(1.2); s.still('search'); s.key('ctrl+a', 'BackSpace')
    # --- новая запись ---
    s.note('Надёжный пароль Сейф придумает сам', 'Seif makes up a strong password for you')
    s.click(*NEW); s.wait(.4); s.still('form')
    s.type('Netflix', 80); s.click(770, 221, 'text'); s.type('alex', 80)
    s.zoom(772, 260); s.click(*GENERATE); s.wait(1.6); s.still('generated'); s.unzoom()
    s.click(*SAVE); s.wait(1.5); s.still('saved')
    # --- браузер ---
    s.move(700, 470, 'arrow')
    s.note(None, None)
    seif.send_signal(signal.SIGTERM); seif.wait(10); s.wait(.8); s.still('site')
    s.note('В Chrome Сейф открывается по Ctrl+Shift+Y', 'In Chrome, press Ctrl+Shift+Y')
    s.click(560, 620, 'arrow'); s.key('ctrl+shift+y'); s.wait(1.6); s.still('popup')
    s.zoom(800, 200)
    s.type(MASTER, 40); s.key('Return'); s.wait(2.4); s.still('card')
    s.note('Пароль подставляется, только если адрес сайта совпал', 'Fills in only when the site address matches')
    s.click(*FILL); s.wait(.5); s.still('fill'); s.unzoom(); s.wait(1); s.key('Escape'); s.wait(.4)
    s.zoom(560, 420); s.click(*LOGIN); s.wait(1.6); s.still('welcome'); s.unzoom()
    s.note(None, None); s.wait(.5)
    chrome.send_signal(signal.SIGTERM); s.kind = 'arrow'; s.move(W - 30, H - 20, 'arrow', .8); s.wait(4.2); s.still('end')


# Места кнопок на экране.
PEEK, COPY, NEW = (942, 227), (1017, 227), (920, 28)
GENERATE, SAVE = (1062, 292), (508, 538)
FILL, LOGIN = (788, 232), (560, 520)


def save(s, length):
    json.dump(dict(version=1, samples=s.samples), open(f'{OUT}/seif.mp4.cursor.json', 'w'))
    json.dump([dict(n, endMs=n['endMs'] or length) for n in s.notes], open(f'{OUT}/notes.json', 'w'), ensure_ascii=False)
    editor = dict(wallpaper='linear-gradient(135deg, #2f8a6a 0%, #1f6b52 45%, #123f31 100%)', shadowIntensity=.6, padding=dict(top=0, bottom=180, left=10, right=10, linked=False),  # снизу место для подписи
                  borderRadius=2, aspectRatio='16:9',
                  zoomRegions=s.zooms, connectZooms=True, cursorStyle='tahoe', showCursor=True, cursorClickEffect='ripple')
    json.dump(dict(version=2, projectId='seif-demo-' + LANG, videoPath=f'{OUT}/seif.mp4', editor=editor), open(f'{OUT}/seif.recordly', 'w'), ensure_ascii=False, indent=1)
    print('секунд:', length / 1000)


main()
