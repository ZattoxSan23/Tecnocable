<?php
declare(strict_types=1);

// PHP 7.4+ with ext-curl. Configure credentials through environment variables.
if (($argv[1] ?? '') === 'example') {
    echo json_encode([
        'customer_ref' => 'TC-FRANK-DEMO-001',
        'dni' => '99004001',
        'username' => '99004001-01',
        'display_name' => 'Cliente de prueba Frank',
        'password_hash' => password_hash('Prueba-Frank-2026!', PASSWORD_BCRYPT, ['cost' => 10]),
        'status' => 'ACTIVE',
        'extra_screens' => 0,
        'extra_screens_expires_at' => null,
        'revision' => 1,
    ], JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_THROW_ON_ERROR) . PHP_EOL;
    exit(0);
}
$endpoint = $argv[1] ?? '';
$path = $argv[2] ?? '';
if (!in_array($endpoint, ['customer-service', 'customer-batch'], true) || !is_file($path)) {
    fwrite(STDERR, "Uso: php client.php customer-service|customer-batch archivo.json\n");
    exit(1);
}
$base = rtrim(getenv('TECNOCABLE_API_BASE') ?: '', '/');
$secret = getenv('PHP_SYNC_SECRET') ?: '';
if ($base === '' || strlen($secret) < 32) {
    fwrite(STDERR, "Configura TECNOCABLE_API_BASE y PHP_SYNC_SECRET en el entorno del servidor PHP.\n");
    exit(1);
}
$body = file_get_contents($path);
json_decode($body, true, 512, JSON_THROW_ON_ERROR);
$signature = hash_hmac('sha256', $body, $secret);
$ch = curl_init($base . '/v1/integrations/php/' . $endpoint);
curl_setopt_array($ch, [
    CURLOPT_POST => true,
    CURLOPT_POSTFIELDS => $body,
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_CONNECTTIMEOUT => 5,
    CURLOPT_TIMEOUT => 30,
    CURLOPT_HTTPHEADER => ['Content-Type: application/json', 'X-Tecnocable-Signature: sha256=' . $signature],
]);
$response = curl_exec($ch);
$status = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
if ($response === false) {
    fwrite(STDERR, 'Error de conexión: ' . curl_error($ch) . PHP_EOL);
    curl_close($ch);
    exit(1);
}
curl_close($ch);
echo 'HTTP ' . $status . PHP_EOL . $response . PHP_EOL;
if ($status >= 400) { exit(1); }
if ($endpoint === 'customer-batch') {
    $result = json_decode($response, true, 512, JSON_THROW_ON_ERROR);
    foreach ($result['results'] ?? [] as $item) {
        if ($item['status'] >= 400) { exit(2); }
    }
}
