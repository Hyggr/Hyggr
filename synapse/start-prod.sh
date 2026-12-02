#!/bin/sh
# Starts Synapse in production (compose.prod.yml): writes this instance's
# address and the shared secret from the environment into /data, readable only
# by Synapse, then starts it with them on top of homeserver.yaml and prod.yaml.
# The database password reaches Synapse as PGPASSWORD, not through a file.
set -eu

# The values are pasted into YAML, so keep them to characters that need no quoting.
for value in "$HYGGR_SERVER_NAME" "$HYGGR_PUBLIC_URL"; do
	case "$value" in
	*[!A-Za-z0-9._:/-]*)
		echo "start-prod.sh: HYGGR_DOMAIN and HYGGR_SERVER_NAME may only use letters, digits and . _ : / -" >&2
		exit 1
		;;
	esac
done

umask 077
printf 'server_name: "%s"\npublic_baseurl: "%s/"\n' "$HYGGR_SERVER_NAME" "$HYGGR_PUBLIC_URL" >/data/instance.yaml
printf '%s' "$HYGGR_SHARED_SECRET" >/data/shared_secret
chown 991:991 /data/instance.yaml /data/shared_secret

# Email (confirming an address, a forgotten password), if .env names a mail
# server. Written as JSON, which Synapse reads as YAML, so any password works.
set -- /config/homeserver.yaml /config/prod.yaml /data/instance.yaml
if [ -n "${HYGGR_SMTP_HOST:-}" ]; then
	python -c '
import json, os
e = os.environ
print(json.dumps({"email": {
    "smtp_host": e["HYGGR_SMTP_HOST"],
    "smtp_port": int(e.get("HYGGR_SMTP_PORT") or 587),
    "smtp_user": e["HYGGR_SMTP_USER"],
    "smtp_pass": e["HYGGR_SMTP_PASSWORD"],
    "require_transport_security": True,
    "notif_from": "%(app)s <" + e["HYGGR_SMTP_FROM"] + ">",
    "app_name": "Hyggr",
}}))' >/data/email.yaml
	chown 991:991 /data/email.yaml
	set -- "$@" /data/email.yaml
fi

exec sh /config/start.sh "$@"
