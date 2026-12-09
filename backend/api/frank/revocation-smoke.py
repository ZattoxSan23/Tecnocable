"""Synthetic staging test. Needs .env.local and hashes.json in working directory.
Does not print credentials or tokens. Leaves the synthetic account cancelled.
"""
import hashlib
import hmac
import json
import time
from pathlib import Path
import urllib.request
import urllib.error

config = dict(line.strip().split('=', 1) for line in Path('.env.local').read_text().splitlines() if '=' in line)
base = config['TECNOCABLE_API_BASE'].rstrip('/')
secret = config['PHP_SYNC_SECRET'].encode()
hashes = json.loads(Path('hashes.json').read_text())
customer = {
    'customer_ref': 'TC-SECURITY-SMOKE', 'dni': '99004003',
    'display_name': 'Synthetic security test', 'password_hash': hashes['a'],
    'status': 'ACTIVE', 'expires_at': '2027-12-31T23:59:59Z',
    'extra_screens': 0, 'extra_screens_expires_at': None,
    'revision': int(time.time() * 1000),
}

def request(path, payload=None, token=None):
    headers = {'Content-Type': 'application/json'}
    body = None if payload is None else json.dumps(payload, separators=(',', ':')).encode()
    if path.startswith('/v1/integrations/php/'):
        headers['X-Tecnocable-Signature'] = 'sha256=' + hmac.new(secret, body, hashlib.sha256).hexdigest()
    if token:
        headers['Authorization'] = 'Bearer ' + token
    req = urllib.request.Request(base + path, data=body, headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=15) as res:
            return res.status, res.read()
    except urllib.error.HTTPError as err:
        return err.code, err.read()

def sync(want=200):
    code, _ = request('/v1/integrations/php/customer-service', customer)
    assert code == want, ('sync', code, want)

def login(password, want=200):
    code, body = request('/v1/auth/login', {'dni': customer['dni'], 'password': password})
    assert code == want, ('login', code, want)
    return json.loads(body)

def access(session, want):
    code, _ = request('/v1/profiles', token=session['access_token'])
    assert code == want, ('access', code, want)

def rejected_refresh(session):
    code, _ = request('/v1/auth/refresh', {'refresh_token': session['refresh_token']})
    assert code == 401, ('refresh', code)

sync()
old = login('Security-Test-A!')
access(old, 200)
customer['revision'] += 1
sync()
access(old, 200)
old_revision = customer['revision']
customer['revision'] += 1
customer['password_hash'] = hashes['b']
sync()
access(old, 401)
rejected_refresh(old)
login('Security-Test-A!', 401)
current = login('Security-Test-B!')
access(current, 200)
customer['revision'] = old_revision
customer['password_hash'] = hashes['a']
sync(204)
access(current, 200)
customer['revision'] = old_revision + 2
code, body = request('/v1/integrations/php/customer-batch', {'customers': [customer]})
assert code == 200 and json.loads(body)['results'][0]['status'] == 200
access(current, 401)
rejected_refresh(current)
final = login('Security-Test-A!')
access(final, 200)
customer['revision'] += 1
customer['status'] = 'CANCELLED'
customer.pop('password_hash')
sync()
print('PASS: live individual/batch reset, access and refresh revocation, stale revision, unchanged hash, new login; synthetic account cancelled')
