#!/usr/bin/env python3
"""Check the running seminar stack, temporarily stopping its dependencies."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid

ROOT = Path(__file__).resolve().parents[1]
BASE = os.environ.get('APP_URL', 'http://127.0.0.1:18080').rstrip('/')


def compose(*args):
    return subprocess.check_output(['docker', 'compose', *args], cwd=ROOT, text=True).strip()


def request(text=None, path=None, method='GET'):
    path = path or '/api/uppercase?' + urllib.parse.urlencode({'text': text})
    try:
        response = urllib.request.urlopen(urllib.request.Request(BASE + path, method=method), timeout=8)
    except urllib.error.HTTPError as error:
        response = error
    with response:
        return response.status, response.headers, response.read()


def expect(text, status, cache=None):
    code, headers, body = request(text)
    assert code == status, (code, body)
    if cache:
        assert headers.get('X-Cache') == cache, dict(headers)
        assert json.loads(body) == {'text': text, 'result': text.upper()}, body


def wait_for(text):
    for _ in range(40):
        if request(text)[0] == 200:
            return
        time.sleep(0.25)
    raise AssertionError('services did not recover')


def main():
    text = 'hello-compose-' + uuid.uuid4().hex
    key = 'uppercase:' + hashlib.sha256(text.encode()).hexdigest()
    assert request(path='/health')[0] == 200
    expect('', 400)
    expect('x' * 4097, 400)
    assert request(path='/api/uppercase?text=hello', method='POST')[0] == 405
    expect(text, 200, 'MISS')
    expect(text, 200, 'HIT')
    assert int(compose('exec', '-T', 'redis', 'redis-cli', 'TTL', key)) > 0
    try:
        compose('stop', 'screamer')
        expect(text, 200, 'HIT')
        expect(text + '-uncached', 502)
        compose('start', 'screamer')
        wait_for(text + '-recovery')
        compose('stop', 'redis')
        expect(text, 503)
    finally:
        compose('start', 'screamer', 'redis')
    wait_for(text + '-restored')
    print('OK: MISS → HIT, TTL, validation, C++ outage, Redis outage, recovery')


if __name__ == '__main__':
    main()
