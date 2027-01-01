"""Демонстрационный сайт: страница входа магазина на https://shop.example.com."""
import http.server
import ssl
import sys

LANG = sys.argv[1]
T = {
    'ru': dict(shop='Магазин', enter='Вход в личный кабинет', user='Логин', pw='Пароль', go='Войти', hi='С возвращением!', text='Вы вошли в личный кабинет.'),
    'en': dict(shop='Shop', enter='Sign in to your account', user='Username', pw='Password', go='Sign in', hi='Welcome back!', text='You are signed in.'),
}[LANG]
STYLE = '''body{margin:0;min-height:100vh;display:grid;place-items:center;font:16px/1.4 "Segoe UI",sans-serif;background:linear-gradient(160deg,#eaf1fb,#f7f3ec);color:#1d2330}
form,main{width:340px;padding:32px;display:grid;gap:10px;background:#fff;border-radius:16px;box-shadow:0 18px 50px rgb(40 60 100/.14)}b{font-size:22px}p{margin:0 0 8px;color:#667}
label{font-size:13px;color:#667}input{padding:11px 12px;font:inherit;border:1px solid #cfd6e2;border-radius:8px}button{margin-top:8px;padding:12px;font:inherit;font-weight:600;color:#fff;background:#3366cc;border:0;border-radius:8px}'''
LOGIN = f'<form method=post><b>{T["shop"]}</b><p>{T["enter"]}</p><label>{T["user"]}</label><input name=login autocomplete=username><label>{T["pw"]}</label><input name=password type=password><button>{T["go"]}</button></form>'
DONE = f'<main><b>{T["hi"]}</b><p>{T["text"]}</p></main>'


class Site(http.server.BaseHTTPRequestHandler):
    def page(self, body):
        data = f'<!doctype html><html lang={LANG}><meta charset=utf-8><link rel=icon href="data:,"><title>{T["shop"]}</title><style>{STYLE}</style>{body}'.encode()
        self.send_response(200)
        self.send_header('Content-Type', 'text/html; charset=utf-8')
        self.send_header('Content-Length', str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        self.page(LOGIN)

    def do_POST(self):
        self.rfile.read(int(self.headers['Content-Length']))
        self.page(DONE)

    def log_message(self, *_):
        pass


server = http.server.ThreadingHTTPServer(('127.0.0.1', 8443), Site)
context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
context.load_cert_chain(sys.argv[2])
server.socket = context.wrap_socket(server.socket, server_side=True)
server.serve_forever()
