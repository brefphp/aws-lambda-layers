<?php declare(strict_types=1);

require_once __DIR__ . '/utils.php';

$extensions = [
    'gd' => function_exists('gd_info'),
    'gmp' => function_exists('gmp_add'),
    'pdo_dblib' => in_array('dblib', \PDO::getAvailableDrivers(), true),
    // ds 2.x API (Vector was removed in 2.0)
    'ds2' => class_exists(\Ds\Seq::class) && ! class_exists(\Ds\Vector::class),
    'imagick' => class_exists(\Imagick::class),
    'intl' => class_exists(\Collator::class),
    'apcu' => function_exists('apcu_add'),
    'soap' => class_exists(\SoapClient::class),
    // TODO redis is not available on PHP 8.5 yet
    'redis' => PHP_VERSION_ID >= 80500 ? true : class_exists(\Redis::class),
    'tideways' => class_exists(\Tideways\Profiler::class),
];

$extensionDir = ini_get('extension_dir');
if ($extensionDir !== '/usr/local/lib/php/extensions') {
    error("extension_dir points to $extensionDir instead of /usr/local/lib/php/extensions");
}
success("[Extension] extension_dir points to /usr/local/lib/php/extensions");

foreach ($extensions as $extension => $test) {
    if (! $test) {
        error($extension . ' extension was not loaded');
    }
    success("[Extension] $extension");
}

// gd must support the common image formats and fonts
$gdInfo = gd_info();
foreach (['JPEG Support', 'PNG Support', 'WebP Support', 'FreeType Support'] as $feature) {
    if (empty($gdInfo[$feature])) {
        error("gd was compiled without $feature");
    }
    success("[Extension] gd: $feature");
}

// ds 1.x (up to PHP 8.5), enabled instead of ds2
if (PHP_VERSION_ID < 80600) {
    $command = escapeshellarg(PHP_BINARY) . ' -n -d extension_dir=' . escapeshellarg(ini_get('extension_dir'))
        . ' -d extension=ds1 -r ' . escapeshellarg('echo phpversion("ds"), " ", class_exists(Ds\Vector::class) ? "Vector" : "";');
    $output = trim((string) shell_exec($command . ' 2>&1'));
    if (! preg_match('/^1\.\d+\.\d+ Vector$/', $output)) {
        error("ds1 extension was not loaded: $output");
    }
    success("[Extension] ds1 ($output)");
}

// imagick must read and write the common image formats
foreach (['png', 'jpeg', 'gif', 'webp', 'avif'] as $format) {
    try {
        $image = new \Imagick;
        $image->newImage(16, 16, 'red');
        $image->setImageFormat($format);
        $blob = $image->getImageBlob();
        $read = new \Imagick;
        $read->readImageBlob($blob);
    } catch (\Throwable $e) {
        error("imagick cannot read/write $format: {$e->getMessage()}");
    }
    success("[Extension] imagick: $format");
}
