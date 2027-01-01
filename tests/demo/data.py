"""Подставляет в выдуманные записи слова на нужном языке."""
import sys

WORDS = {
    'ru': dict(work='Работа', personal='Личное', home='Дом', shop='Магазин', mail='Почта', server='Сервер', ghnote='Рабочий аккаунт', srvnote='Вход только по VPN'),
    'en': dict(work='Work', personal='Personal', home='Home', shop='Shop', mail='Mail', server='Server', ghnote='Work account', srvnote='VPN only'),
}
text = open(sys.argv[1], encoding='utf8').read()
for name, word in WORDS[sys.argv[2]].items():
    text = text.replace('{' + name + '}', word)
sys.stdout.buffer.write(text.encode())
