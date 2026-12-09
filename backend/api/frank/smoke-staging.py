"""Synthetic staging smoke. Never use a real customer's identity.

Run after client.php example created customer.json and the PHP client sent it.
Reads .env.local and customer.json in current directory; never prints secrets/tokens.
"""
import hashlib
import hmac
import json
from pathlib import Path
import urllib.request
import urllib.error
from datetime import datetime, timedelta, timezone

config = dict(line.strip().split('=', 1) for line in Path('.env.local').read_text().splitlines() if '=' in line)
base = config['TECNOCABLE_API_BASE'].rstrip('/')
secret = config['PHP_SYNC_SECRET'].encode()
customer = json.loads(Path('customer.json').read_text())
assert customer['customer_ref'] == 'TC-FRANK-DEMO-001' and customer['dni'] == '99004001'

def request(path, payload, signed=True, invalid_signature=False):
    body = json.dumps(payload, separators=(',', ':')).encode()
    headers = {'Content-Type': 'application/json'}
    if signed:
        headers['X-Tecnocable-Signature'] = 'sha256=' + hmac.new(secret, body, hashlib.sha256).hexdigest()
    if invalid_signature:
        headers['X-Tecnocable-Signature'] = 'sha256=' + '0' * 64
    req = urllib.request.Request(base + path, data=body, headers=headers, method='POST')
    try:
        with urllib.request.urlopen(req, timeout=15) as res:
            return res.status, res.read()
    except urllib.error.HTTPError as err:
        return err.code, err.read()

route = '/v1/integrations/php/customer-service'
def update(want=200):
    status, _ = request(route, customer)
    assert status == want, ('sync', status, want)

def login(want=200, screens=None, password='Prueba-Frank-2026!'):
    status, body = request('/v1/auth/login', {'username': customer['username'], 'password': password}, signed=False)
    assert status == want, ('login', status, want)
    if screens is not None:
        data = json.loads(body)
        assert data['customer']['plan']['max_concurrent_streams'] == screens
        assert sum(bool(p['principal']) for p in data['profiles']) == 1
    print('login', status, 'screens', screens)

login(screens=2)
login(want=401, password='wrong-password')
update(204)
assert request(route, customer, invalid_signature=True)[0] == 401
customer.pop('password_hash')
customer['revision'] += 1
customer['status'] = 'SUSPENDED'
update()
login(want=403)
customer['revision'] += 1
customer['status'] = 'ACTIVE'
customer['extra_screens'] = 1
customer['extra_screens_expires_at'] = (datetime.now(timezone.utc) + timedelta(days=1)).isoformat()
update()
login(screens=3)
customer['revision'] += 1
customer['expires_at'] = '2020-01-01T00:00:00Z'
update()
login(screens=3)
customer['revision'] += 1
customer.pop('expires_at')
customer['extra_screens'] = 0
customer['extra_screens_expires_at'] = None
status, body = request('/v1/integrations/php/customer-batch', {'customers': [customer, {'invalid': True}]})
assert status == 200
assert [r['status'] for r in json.loads(body)['results']] == [200, 400]
login(screens=2)
update(204)
Path('customer-current.json').write_text(json.dumps(customer, indent=2))
print('PASS: PHP bcrypt login, profile, signature, replay, suspension, historical expiry ignored, extras, partial batch')
print('Synthetic account final revision:', customer['revision'])
