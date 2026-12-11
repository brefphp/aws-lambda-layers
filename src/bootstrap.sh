#!/bin/sh

# Fail on error
set -e

export OPENSSL_CONF="${OPENSSL_CONF:-/opt/bref/etc/openssl.cnf}"

while true
do
    # We redirect stderr to stdout so that everything
    # written on the output ends up in Cloudwatch automatically
    php "/opt/bref/bootstrap.php" 2>&1
done
