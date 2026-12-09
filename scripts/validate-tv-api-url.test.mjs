import test from 'node:test';
import assert from 'node:assert/strict';
import { validateTVApiURL } from './validate-tv-api-url.mjs';

for (const bad of ['', 'http://192.168.6.39:8088/', 'https://go.invalid/', 'https://localhost/', 'https://127.0.0.1/', 'https://[::1]/', 'https://api.local/', 'https://api.example.com/v1', 'https://user:pass@api.example.com/', 'https://api.example.com/?token=x']) {
  test(`rejects unsafe release API base: ${bad ? bad.replace(/user:pass/, '<credentials>') : '<empty>'}`, () => {
    assert.throws(() => validateTVApiURL(bad), /HTTPS|API|origen/i);
  });
}

test('accepts a public HTTPS API origin', () => {
  assert.equal(validateTVApiURL('https://vodtc.tecnocablegestion.com/'), 'https://vodtc.tecnocablegestion.com/');
});
