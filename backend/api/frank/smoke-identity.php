<?php
declare(strict_types=1);

// Synthetic staging verification. Reads the shared secret from the environment.
$base = rtrim((string) getenv('TECNOCABLE_API_BASE'), '/');
$secret = (string) getenv('PHP_SYNC_SECRET');
if ($base === '' || strlen($secret) < 32) {
    throw new RuntimeException('Missing staging configuration');
}

function postJson(string $path, array $payload, bool $signed = false): array
{
    global $base, $secret;
    $body = json_encode($payload, JSON_THROW_ON_ERROR);
    $headers = ["Content-Type: application/json"];
    if ($signed) {
        $headers[] = 'X-Tecnocable-Signature: sha256=' . hash_hmac('sha256', $body, $secret);
    }
    $context = stream_context_create(['http' => [
        'method' => 'POST', 'header' => implode("\r\n", $headers),
        'content' => $body, 'ignore_errors' => true, 'timeout' => 15,
    ]]);
    $response = file_get_contents($base . $path, false, $context);
    if ($response === false || !preg_match('/^HTTP\/\S+ (\d{3})/', $http_response_header[0] ?? '', $match)) {
        throw new RuntimeException('Staging request failed');
    }
    return [(int) $match[1], $response];
}

function expect(int $wanted, array $result, string $step): array
{
    if ($result[0] !== $wanted) {
        throw new RuntimeException($step . ': HTTP ' . $result[0] . ', expected ' . $wanted);
    }
    return json_decode($result[1], true) ?: [];
}

$suffix = strtoupper(bin2hex(random_bytes(4)));
$dni = '99009998';
$password = 'Staging-' . bin2hex(random_bytes(8));
$first = [
    'customer_ref' => 'TC-IDENTITY-SMOKE-A-' . $suffix,
    'dni' => $dni, 'username' => 'TC' . $suffix,
    'display_name' => 'Cliente sintetico A',
    'password_hash' => password_hash($password, PASSWORD_BCRYPT, ['cost' => 10]),
    'status' => 'ACTIVE', 'extra_screens' => 0,
    'extra_screens_expires_at' => null, 'revision' => 1,
];
$second = $first;
$second['customer_ref'] = 'TC-IDENTITY-SMOKE-B-' . $suffix;
$second['username'] = $dni . '-' . $suffix;
$created = [];
try {
    expect(200, postJson('/v1/integrations/php/customer-service', $first, true), 'create first');
    $created[] = $first;
    expect(200, postJson('/v1/integrations/php/customer-service', $second, true), 'create second');
    $created[] = $second;
    expect(204, postJson('/v1/integrations/php/customer-service', $first, true), 'idempotent replay');

    foreach ([$first, $second] as $account) {
        $login = expect(200, postJson('/v1/auth/login', ['username' => $account['username'], 'password' => $password]), 'login');
        if (($login['customer']['customer_ref'] ?? '') !== $account['customer_ref']) {
            throw new RuntimeException('Login selected the wrong service');
        }
    }
    expect(401, postJson('/v1/auth/login', ['dni' => $dni, 'password' => $password]), 'ambiguous DNI');

    $change = ['customer_ref' => $first['customer_ref'], 'status' => 'SUSPENDED',
        'extra_screens' => 0, 'extra_screens_expires_at' => null, 'revision' => 2];
    expect(200, postJson('/v1/integrations/php/customer-service', $change, true), 'suspend first');
    expect(403, postJson('/v1/auth/login', ['username' => $first['username'], 'password' => $password]), 'first blocked');
    expect(200, postJson('/v1/auth/login', ['username' => $second['username'], 'password' => $password]), 'second still active');

    $change['status'] = 'ACTIVE';
    $change['revision'] = 3;
    $change['expires_at'] = '2020-01-01T00:00:00Z';
    expect(200, postJson('/v1/integrations/php/customer-service', $change, true), 'reactivate');
    expect(200, postJson('/v1/auth/login', ['username' => $first['username'], 'password' => $password]), 'active despite old expiry');
    echo "PASS: same DNI, arbitrary usernames, isolated suspension, reactivation, old expiry ignored\n";
} finally {
    foreach ($created as $account) {
        $cancel = ['customer_ref' => $account['customer_ref'], 'status' => 'CANCELLED',
            'extra_screens' => 0, 'extra_screens_expires_at' => null, 'revision' => 100];
        $result = postJson('/v1/integrations/php/customer-service', $cancel, true);
        if ($result[0] !== 200 && $result[0] !== 204) {
            echo 'WARNING: synthetic account cleanup returned HTTP ' . $result[0] . "\n";
        }
    }
}
