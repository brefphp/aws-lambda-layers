<?php declare(strict_types=1);

require_once __DIR__ . '/utils.php';

// Usage: php test_8_tideways_invocation.php <enabled|disabled>
$expectEnabled = ($argv[1] ?? '') === 'enabled';

waitForPort('127.0.0.1', 8080);

$ch = curl_init('http://127.0.0.1:8080/2015-03-31/functions/function/invocations');
curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
curl_setopt($ch, CURLOPT_POST, true);
curl_setopt($ch, CURLOPT_POSTFIELDS, file_get_contents(__DIR__ . '/test_5_event.json'));
$response = curl_exec($ch);
if ($response === false) {
    error('Curl error: ' . curl_error($ch));
}
$response = json_decode($response, true, 512, JSON_THROW_ON_ERROR);
$state = json_decode($response['body'] ?? 'null', true);
if (! is_array($state)) {
    error('Unexpected response: ' . json_encode($response));
}

$daemonRunning = trim((string) shell_exec('pgrep -x tideways-daemon')) !== '';

if ($expectEnabled) {
    if (! $state['loaded']) error('The Tideways extension is not loaded with TIDEWAYS_APIKEY set');
    if ($state['connection'] !== 'tcp://127.0.0.1:9135') error('Unexpected TIDEWAYS_CONNECTION: ' . json_encode($state));
    if ($state['bref_daemon'] !== '1') error('BREF_TIDEWAYS_DAEMON is not set');
    if (! $daemonRunning) error('The Tideways daemon is not running');
    // The PHP extension can reach the daemon
    $socket = @fsockopen('127.0.0.1', 9135, $errno, $errstr, 1);
    if ($socket === false) error("The Tideways daemon does not listen on 127.0.0.1:9135: $errstr");
    fclose($socket);
    success('[Invoke] Tideways enabled');
} else {
    if ($state['loaded']) error('The Tideways extension is loaded without TIDEWAYS_APIKEY');
    if ($daemonRunning) error('The Tideways daemon runs without TIDEWAYS_APIKEY');
    success('[Invoke] Tideways disabled');
}
