<?php declare(strict_types=1);

return function ($event, \Bref\Context\Context $context) {
    // Support for test 7
    if ($event === 'list_extensions') {
        return get_loaded_extensions();
    }

    $key = openssl_pkey_new();

    return [
        'event' => $event,
        'server' => $_SERVER,
        'openssl_key_and_csr' => $key !== false && openssl_csr_new(['commonName' => 'bref.invalid'], $key) !== false,
        'memory_limit' => ini_get('memory_limit'),
    ];
};
