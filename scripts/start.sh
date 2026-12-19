#!/usr/bin/env bash
#
# Run the whole stack: the server's three APIs and the auth, my, admin and
# docs apps. Each app renders its pages and passes its API paths on to its own
# API (src/hooks.server.ts), so the browser talks to one origin per app:
#
#   http://localhost:5173  the sign-in pages and the provider (the issuer)
#   http://localhost:5176  the account, signed in at the issuer
#   http://localhost:5174  the panel and the admin API
#   http://localhost:5175  the API documentation
#
#   scripts/start.sh dev   the apps as Vite dev servers, with hot reload
#   scripts/start.sh prod  the API and the apps built, and run as they are
#                          deployed: bin/id and `node build`
#
# The production containers are docker-compose.yml, on a server (DEPLOY.md).
#
# The API logs to this terminal; the apps log to .logs/<name>.log.
# Ctrl-C stops everything.

set -euo pipefail
. "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

mode="${1:-dev}"
[[ $mode == dev || $mode == prod ]] || die "usage: scripts/start.sh dev|prod"

need go "https://go.dev/dl"
need node "https://nodejs.org"
need bun "https://bun.sh"

# These are the stack's addresses whatever .env.local says: the API builds every URL
# it hands out, and decides which origins it believes, from them. The apps'
# servers, on this machine, are the one proxy it trusts: they send it the
# caller's address.
#
# ID_PUBLIC_AUTH_URL, from the command line, is where browsers and phones
# reach the sign-in app instead, through a tunnel to port 5173 (ngrok, say): it
# is then the issuer, the sign-in app's origin, and a host its dev server takes.
auth_url="${ID_PUBLIC_AUTH_URL:-http://localhost:5173}"
auth_url="${auth_url%/}"
host_of() { local rest="${1#*://}"; rest="${rest%%/*}"; echo "${rest%%:*}"; }
export ID_ISSUER="$auth_url"
export ID_MY_URL=http://localhost:5176
export ID_ADMIN_URL=http://localhost:5174
export ID_TRUSTED_PROXIES=127.0.0.1/32,::1/128
load_env

# Each API has a port of its own, and only its app's server calls it: whatever
# interface .env.local names, they stay on this machine.
port_of() { local port="${1:-$2}"; echo "${port##*:}"; }
auth_port="$(port_of "${ID_AUTH_ADDR:-}" 8080)"
my_port="$(port_of "${ID_MY_ADDR:-}" 8081)"
admin_port="$(port_of "${ID_ADMIN_ADDR:-}" 8082)"
export ID_AUTH_ADDR="127.0.0.1:$auth_port" ID_MY_ADDR="127.0.0.1:$my_port" ID_ADMIN_ADDR="127.0.0.1:$admin_port"

# The account app signs in at the issuer as the built-in "my" client with this
# secret, and seals its session cookie with this key: both made for this run
# unless .env.local keeps them (a session then outlives a restart).
export ID_MY_CLIENT_SECRET="${ID_MY_CLIENT_SECRET:-$(openssl rand -base64 32)}"
export MY_SESSION_KEY="${MY_SESSION_KEY:-$(openssl rand -base64 32)}"

# name  port  API
apps=(
	"auth  5173  $auth_port"
	"my    5176  $my_port"
	"admin 5174  $admin_port"
	"docs  5175  $auth_port"
)

# app_env <name> <API port>: what the app's server is told.
app_env() {
	echo "API_URL=http://127.0.0.1:$2"
	if [[ $1 == my ]]; then
		echo "AUTH_API_URL=http://127.0.0.1:$auth_port"
		echo "ISSUER=$auth_url"
		echo "MY_CLIENT_SECRET=$ID_MY_CLIENT_SECRET"
		echo "MY_SESSION_KEY=$MY_SESSION_KEY"
	fi
}

logs="$root/.logs"
mkdir -p "$logs" bin

# A port is taken when anything at all answers on it (curl exit 7: refused).
for port in "$auth_port" "$my_port" "$admin_port" 5173 5174 5175 5176; do
	code=0 && curl -s -o /dev/null --max-time 1 "http://localhost:$port" || code=$?
	[[ $code == 7 ]] || die "port $port is already in use"
done

for app in "${apps[@]}"; do
	read -r name _ <<<"$app"
	[[ -d web/$name/node_modules ]] || die "web/$name has no dependencies — run make setup"
done

# Background jobs ignore Ctrl-C, so stopping is done here, for all of them.
pids=()
trap 'trap - EXIT; kill ${pids[@]+"${pids[@]}"} 2>/dev/null; wait' EXIT
trap 'exit 0' INT TERM # stopping on purpose is not a failure

# ready <name> <url> <pid>: report once it answers, or show why it died.
ready() {
	for _ in $(seq 240); do
		kill -0 "$3" 2>/dev/null || { printf '\n✗ %s stopped — .logs/%s.log:\n' "$1" "$1"; tail -n 20 "$logs/$1.log"; return; }
		curl -s -o /dev/null --max-time 2 "$2" && { echo "✓ $1 on $2"; return; }
		sleep 0.5
	done
}

echo "==> building ($mode)"
if [[ $mode == prod ]]; then
	go build -trimpath -o bin/id ./cmd/id
	for app in "${apps[@]}"; do
		read -r name port _ <<<"$app"
		# The app's own address is built into it (vite.config.ts).
		origin="http://localhost:$port"
		[[ $name == auth ]] && origin="$auth_url"
		(cd "web/$name" && ORIGIN="$origin" bun run build) >"$logs/$name.log" 2>&1 || {
			tail -n 20 "$logs/$name.log"
			die "web/$name did not build — .logs/$name.log"
		}
	done
else
	go build -o bin/id ./cmd/id
fi

for app in "${apps[@]}"; do
	read -r name port api <<<"$app"
	settings=()
	while IFS= read -r setting; do settings+=("$setting"); done < <(app_env "$name" "$api")
	if [[ $mode == prod ]]; then
		# adapter-node's server, on loopback like the dev server, taking a
		# body as large as the API does (a logo, a SAML response): its own
		# default is 512K.
		(cd "web/$name" && exec env "${settings[@]}" NODE_ENV=production HOST=127.0.0.1 PORT=$port \
			BODY_SIZE_LIMIT=1M node build) >>"$logs/$name.log" 2>&1 &
	else
		# Vite's dev server answers only the hosts it knows: the tunnel's too.
		hosts=""
		[[ $name == auth && $auth_url != http://localhost:* ]] && hosts="$(host_of "$auth_url")"
		(cd "web/$name" && exec env "${settings[@]}" __VITE_ADDITIONAL_SERVER_ALLOWED_HOSTS="$hosts" node_modules/.bin/vite dev) >"$logs/$name.log" 2>&1 &
	fi
	pids+=($!)
	ready "$name" "http://localhost:$port" $! &
	pids+=($!)
done

echo "==> ID ($mode, MODE=${MODE:-prod}) — open http://localhost:5174/login — logs in .logs/"
bin/id &
pids+=($!)
wait $!
