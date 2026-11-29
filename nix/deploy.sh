# Deploys the newest commit on $BRANCH of $REPO whose CI passed: builds it into
# the profile $PROFILE, restarts the services, checks that they answer, and rolls
# back if they don't. Run by <name>-deploy.service on a timer (nix/module.nix).
#
# Environment: REPO, BRANCH, PROFILE, SERVER_UNIT, SYNAPSE_UNIT, SERVER_URL,
# SYNAPSE_URL; STATE_DIRECTORY and, for a private repository,
# $CREDENTIALS_DIRECTORY/token from systemd.

# Errors inside $(...) count too, so a failed API call can't look like a verdict.
shopt -s inherit_errexit

state=${STATE_DIRECTORY:?}
deployed=$(cat "$state/deployed" 2>/dev/null || true)
failed=$(cat "$state/failed" 2>/dev/null || true)

# A bare token, or a nix.conf line like "access-tokens = github.com=<token>".
token=""
if [ -n "${CREDENTIALS_DIRECTORY:-}" ] && [ -e "$CREDENTIALS_DIRECTORY/token" ]; then
	token=$(sed -E 's/.*=[[:space:]]*//' "$CREDENTIALS_DIRECTORY/token" | tr -d '[:space:]')
fi
auth=()
if [ -n "$token" ]; then
	auth=(-H "Authorization: Bearer $token")
	# For fetching the repository. In the environment, so ps doesn't show it.
	export NIX_CONFIG="access-tokens = github.com=$token"
fi

# A GitHub API call. On an error, says which call and GitHub's own message
# (e.g. that the token lacks a permission).
api() {
	local out code
	out=$(curl -sS --retry 2 -w '\n%{http_code}' -H "Accept: application/vnd.github+json" \
		"${auth[@]}" "${GITHUB_API:-https://api.github.com}/repos/$REPO/$1")
	code=${out##*$'\n'}
	out=${out%$'\n'*}
	if [ "$code" != 200 ]; then
		echo "GitHub answered $code to $1: $(jq -r '.message? // empty' <<<"$out" 2>/dev/null || true)" >&2
		return 1
	fi
	printf '%s\n' "$out"
}

# CI's verdict on a commit: green, red or pending. A commit that only changes
# nix/hashes.json (CI's own commit after a merge, which runs no CI) gets its
# parent's verdict.
# CI is GitHub Actions, so its workflow runs for the commit are the verdict (a
# fine-grained token can read those, but not check runs).
verdict() {
	local sha=$1 runs commit
	runs=$(api "actions/runs?head_sha=$sha&per_page=100")
	if [ "$(jq '.total_count' <<<"$runs")" = 0 ]; then
		commit=$(api "commits/$sha")
		if [ "$(jq -r '[.files[].filename] | join(" ")' <<<"$commit")" = nix/hashes.json ]; then
			verdict "$(jq -r '.parents[0].sha' <<<"$commit")"
		else
			echo pending
		fi
		return
	fi
	jq -r '
		if any(.workflow_runs[]; .status != "completed") then "pending"
		elif all(.workflow_runs[]; .conclusion | IN("success", "skipped", "neutral")) then "green"
		else "red" end' <<<"$runs"
}

healthy() {
	for _ in $(seq 60); do
		if curl -fsS -o /dev/null "$SERVER_URL/api/health" &&
			curl -fsS -o /dev/null "$SYNAPSE_URL/_matrix/client/versions"; then
			return 0
		fi
		sleep 2
	done
	return 1
}

sha=$(api "commits/$BRANCH" | jq -r .sha)
if ! [[ $sha =~ ^[0-9a-f]{40}$ ]]; then
	echo "Unexpected answer from GitHub for $BRANCH: $sha" >&2
	exit 1
fi
if [ "$sha" = "$deployed" ] || [ "$sha" = "$failed" ]; then
	exit 0
fi
ci=$(verdict "$sha")
case $ci in
green) ;;
pending)
	echo "$sha: waiting for CI"
	exit 0
	;;
red)
	echo "$sha: CI failed, not deploying"
	echo "$sha" >"$state/failed"
	exit 0
	;;
*)
	echo "$sha: no verdict from GitHub ($ci)" >&2
	exit 1
	;;
esac

echo "Deploying $sha"
old=$(readlink -f "$PROFILE")
if ! nix --extra-experimental-features 'nix-command flakes' build --profile "$PROFILE" \
	"github:$REPO/$sha#hyggr"; then
	echo "$sha: the build failed" >&2
	echo "$sha" >"$state/failed"
	exit 1
fi
new=$(readlink -f "$PROFILE")

# Synapse only when its settings changed, so chats stay up for most deploys.
units=("$SERVER_UNIT")
if ! diff -rq "$old/share/hyggr/synapse" "$new/share/hyggr/synapse" >/dev/null; then
	units=("$SYNAPSE_UNIT" "$SERVER_UNIT")
fi
systemctl restart "${units[@]}"

if healthy; then
	echo "$sha" >"$state/deployed"
	nix-env --profile "$PROFILE" --delete-generations +5
	echo "Deployed $sha"
else
	echo "$sha: the services didn't come up; rolling back" >&2
	nix-env --profile "$PROFILE" --rollback
	systemctl restart "$SYNAPSE_UNIT" "$SERVER_UNIT"
	echo "$sha" >"$state/failed"
	exit 1
fi
