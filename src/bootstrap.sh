#!/bin/sh

# Fail on error
set -e

# Lambda does not apply the image's ENV to custom runtimes: set what PHP needs here.
export PATH="/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
export LAMBDA_TASK_ROOT="${LAMBDA_TASK_ROOT:-/var/task}"
# The handler is passed as the first argument (Lambda container images get it from
# /lambda-entrypoint.sh, which sets _HANDLER)
export _HANDLER="${_HANDLER:-$1}"

# Tideways: setting TIDEWAYS_APIKEY enables the PHP extension and runs the Tideways daemon in the
# execution environment. Nothing starts without it.
if [ -n "$TIDEWAYS_APIKEY" ]; then
    # Load the extension, unless the application's or a layer's php.ini already does
    if ! grep -qsE '^[[:space:]]*extension[[:space:]]*=[[:space:]]*"?tideways' /var/task/php/conf.d/*.ini /opt/bref/etc/php/conf.d/*.ini; then
        export PHP_INI_SCAN_DIR="${PHP_INI_SCAN_DIR:-/etc/php/conf.d:/opt/bref/etc/php/conf.d:/var/task/php/conf.d}:/usr/local/lib/tideways/conf.d"
    fi
    # A remote daemon (e.g. on EC2) can still be used by setting TIDEWAYS_CONNECTION
    if [ -z "$TIDEWAYS_CONNECTION" ]; then
        export TIDEWAYS_CONNECTION="tcp://127.0.0.1:9135"
        # Read by Bref (bref/bref), to wait for the daemon to send its data after each invocation
        export BREF_TIDEWAYS_DAEMON=1
        /usr/local/lib/tideways/bref-tideways &
        TIDEWAYS_PID=$!
        # When Lambda stops the execution environment, it sends SIGTERM to every process, and kills them all
        # as soon as this script exits: wait for the daemon to send the data it has left
        trap 'wait $TIDEWAYS_PID; exit 0' TERM
    fi
fi

while true
do
    # We redirect stderr to stdout so that everything
    # written on the output ends up in Cloudwatch automatically
    php "/var/runtime/bootstrap.php" 2>&1
done
