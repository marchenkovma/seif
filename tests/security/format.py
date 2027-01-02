"""Читает и создаёт файл базы без кода Сейфа, по описанию формата
в internal/vault/vault.go. Так видно, что шифрование действительно
AES-256-GCM с ключом из Argon2id, а не только названо так.

    python3 format.py read файл     файл, который записал Сейф (см. fuzz_test.go)
    python3 format.py make файл     файл для internal/vault/testdata/python.dat

Нужны пакеты argon2-cffi и cryptography.
"""
import json
import os
import struct
import sys

from argon2.low_level import Type, hash_secret_raw
from cryptography.exceptions import InvalidTag
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

HEADER = ">4sBIIB16s12s"


def key(password, salt, passes, memory, threads):
    return hash_secret_raw(password.encode(), salt, time_cost=passes, memory_cost=memory,
                           parallelism=threads, hash_len=32, type=Type.ID)


def read(path, password):
    raw = open(path, "rb").read()
    size = struct.calcsize(HEADER)
    magic, version, passes, memory, threads, salt, nonce = struct.unpack(HEADER, raw[:size])
    assert (magic, version) == (b"SEIF", 1)
    assert (passes, memory, threads) == (3, 256 * 1024, 4), "параметры Argon2id не те, что в документах"
    aes = AESGCM(key(password, salt, passes, memory, threads))
    plain = aes.decrypt(nonce, raw[size:], raw[:size])
    # Соль сюда не входит: она меняет ключ, а здесь ключ уже посчитан.
    for spot in (5, size, len(raw) - 1):
        bad = bytearray(raw)
        bad[spot] ^= 1
        try:
            aes.decrypt(nonce, bytes(bad[size:]), bytes(bad[:size]))
        except InvalidTag:
            continue
        raise AssertionError(f"изменённый байт {spot} не замечен")
    return json.loads(plain)


def make(path, password, entry):
    salt, nonce = os.urandom(16), os.urandom(12)
    head = struct.pack(HEADER, b"SEIF", 1, 3, 256 * 1024, 4, salt, nonce)
    plain = json.dumps({"entries": [entry]}, ensure_ascii=False).encode()
    with open(path, "wb") as f:
        f.write(head + AESGCM(key(password, salt, 3, 256 * 1024, 4)).encrypt(nonce, plain, head))


if sys.argv[1] == "make":
    day = "2027-01-02T00:00:00Z"
    make(sys.argv[2], "пароль для Python 1", {"id": "python", "title": "Из Python", "username": "", "password": 'p№1 "ok"',
                                              "url": "", "folder": "", "notes": "", "created": day, "updated": day})
else:
    entries = read(sys.argv[2], "пароль для Go 1")["entries"]
    assert [(e["title"], e["password"]) for e in entries] == [("Из Go", 'g№2 "ok"')], entries
    print("ok  Python расшифровал базу Сейфа: Argon2id (3 прохода, 256 МиБ, 4 потока) и AES-256-GCM")
