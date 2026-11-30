#!/bin/sh
# Starts Synapse with the given config files (compose.yml and start-prod.sh):
# makes the signing key on the first start, then starts Synapse normally.
set -eu

# Each file becomes "-c file".
n=$#
for f; do set -- "$@" -c "$f"; done
shift "$n"

# A new volume belongs to root; Synapse runs as 991.
[ "$(stat -c %u /data)" = 991 ] || chown -R 991:991 /data
[ -f /data/signing.key ] || gosu 991:991 python -m synapse.app.homeserver "$@" --generate-keys
exec /start.py run "$@"
