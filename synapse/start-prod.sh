#!/bin/sh
# Starts Synapse in production (compose.prod.yml): writes homeserver.yaml and
# the shared secret from the environment into /data, readable only by Synapse,
# makes the signing key on the first start, then starts Synapse normally.
set -eu

: "${SYNAPSE_SERVER_NAME:?is not set}"
: "${PUBLIC_URL:?is not set}"
: "${POSTGRES_PASSWORD:?is not set}"
: "${HYGGR_SHARED_SECRET:?is not set}"

# The values are pasted into YAML, so keep them to characters that need no quoting.
for value in "$SYNAPSE_SERVER_NAME" "$PUBLIC_URL"; do
	case "$value" in
	*[!A-Za-z0-9._:/-]*)
		echo "start-prod.sh: HYGGR_DOMAIN and HYGGR_SERVER_NAME may only use letters, digits and . _ : / -" >&2
		exit 1
		;;
	esac
done
# The secrets also go into the Go server's database URL, where / : @ would break it.
for value in "$POSTGRES_PASSWORD" "$HYGGR_SHARED_SECRET"; do
	case "$value" in
	*[!A-Za-z0-9]*)
		echo "start-prod.sh: secrets may only use letters and digits (make them with 'openssl rand -hex 32')" >&2
		exit 1
		;;
	esac
done

# A new volume belongs to root; Synapse runs as 991.
[ "$(stat -c %u /data)" = 991 ] || chown -R 991:991 /data

umask 077
sed \
	-e "s|__SERVER_NAME__|$SYNAPSE_SERVER_NAME|" \
	-e "s|__PUBLIC_URL__|$PUBLIC_URL|" \
	-e "s|__POSTGRES_PASSWORD__|$POSTGRES_PASSWORD|" \
	/config/homeserver.prod.yaml >/data/homeserver.yaml
printf '%s' "$HYGGR_SHARED_SECRET" >/data/shared_secret
chown 991:991 /data/homeserver.yaml /data/shared_secret

export SYNAPSE_CONFIG_PATH=/data/homeserver.yaml
gosu 991:991 python -m synapse.app.homeserver -c "$SYNAPSE_CONFIG_PATH" --generate-keys
exec /start.py
