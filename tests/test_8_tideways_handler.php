<?php declare(strict_types=1);

// Run by PHP-FPM: report what the Tideways extension sees
echo json_encode([
    'loaded' => extension_loaded('tideways'),
    'connection' => getenv('TIDEWAYS_CONNECTION'),
    'bref_daemon' => getenv('BREF_TIDEWAYS_DAEMON'),
]);
