#!/bin/bash
set -e

CAIDO_PORT=48080
CAIDO_LOG="/tmp/caido_startup.log"
RUNTIME_HOME="${DUCKOPS_RUNTIME_HOME:-/var/lib/duckops/home}"
CAIDO_PID=""

cleanup_on_failure() {
  if [ -n "$CAIDO_PID" ] && kill -0 "$CAIDO_PID" 2>/dev/null; then
    kill "$CAIDO_PID" 2>/dev/null || true
    wait "$CAIDO_PID" 2>/dev/null || true
  fi
}

trap cleanup_on_failure EXIT INT TERM

if [ ! -f /app/certs/ca.p12 ]; then
  echo "ERROR: CA certificate file /app/certs/ca.p12 not found." >&2
  exit 1
fi

# The certificates are copied as root with 600/644 permissions.
# We need to make them readable by the 'duckops' user (who we are running as).
# Since we might not have 'chown' (we are non-root), we'll try to at least ensure readability
# if the directory allows it, but usually the Dockerfile 'USER duckops' means we can't chown.
# However, the Dockerfile copies them, so we'll check if we can read them.
# If not, we'll suggest a Dockerfile fix or try to copy them to a writable location.

mkdir -p "$RUNTIME_HOME" "${XDG_CACHE_HOME:-/var/lib/duckops/xdg-cache}" "${XDG_CONFIG_HOME:-/var/lib/duckops/xdg-config}"

caido-cli --listen 127.0.0.1:${CAIDO_PORT} \
          --allow-guests --no-logging --no-open \
          --import-ca-cert /app/certs/ca.p12 \
          --import-ca-cert-pass "" > "$CAIDO_LOG" 2>&1 &
CAIDO_PID=$!

CAIDO_READY=false
for i in {1..30}; do
  if ! kill -0 $CAIDO_PID 2>/dev/null; then
    echo "ERROR: Caido process died during startup." >&2
    cat "$CAIDO_LOG" 2>/dev/null >&2
    exit 1
  fi
  if curl -s -o /dev/null -w "%{http_code}" http://localhost:${CAIDO_PORT}/graphql/ | grep -qE "^(200|400)$"; then
    CAIDO_READY=true
    break
  fi
  sleep 1
done

if [ "$CAIDO_READY" = false ]; then
  echo "ERROR: Caido API did not become ready within 30 seconds." >&2
  cat "$CAIDO_LOG" 2>/dev/null >&2
  exit 1
fi
sleep 2

TOKEN=""
for attempt in 1 2 3 4 5; do
  RESPONSE=$(curl -sL -X POST -H "Content-Type: application/json" \
    -d '{"query":"mutation LoginAsGuest { loginAsGuest { token { accessToken } } }"}' \
    http://localhost:${CAIDO_PORT}/graphql)
  TOKEN=$(echo "$RESPONSE" | jq -r '.data.loginAsGuest.token.accessToken // empty')
  if [ -n "$TOKEN" ] && [ "$TOKEN" != "null" ]; then break; fi
  sleep $((attempt * 2))
done

if [ -z "$TOKEN" ] || [ "$TOKEN" = "null" ]; then
  echo "ERROR: Failed to get API token from Caido." >&2
  exit 1
fi

export CAIDO_API_TOKEN=$TOKEN

# Create and select a temporary Caido project
CREATE_RESPONSE=$(curl -sL -X POST -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"query":"mutation CreateProject { createProject(input: {name: \"duckops\", temporary: true}) { project { id } } }"}' \
  http://localhost:${CAIDO_PORT}/graphql)
PROJECT_ID=$(echo "$CREATE_RESPONSE" | jq -r '.data.createProject.project.id // empty')
if [ -z "$PROJECT_ID" ] || [ "$PROJECT_ID" = "null" ]; then
  echo "ERROR: Failed to create temporary Caido project." >&2
  echo "$CREATE_RESPONSE" >&2
  exit 1
fi

curl -sL -X POST -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"query":"mutation SelectProject { selectProject(id: \"'$PROJECT_ID'\") { currentProject { project { id } } } }"}' \
  http://localhost:${CAIDO_PORT}/graphql > /dev/null

# Configure proxy env for the current process tree without writing to the rootfs.
export http_proxy=http://127.0.0.1:${CAIDO_PORT}
export https_proxy=http://127.0.0.1:${CAIDO_PORT}
export HTTP_PROXY=http://127.0.0.1:${CAIDO_PORT}
export HTTPS_PROXY=http://127.0.0.1:${CAIDO_PORT}
export ALL_PROXY=http://127.0.0.1:${CAIDO_PORT}
export REQUESTS_CA_BUNDLE=/etc/ssl/certs/ca-certificates.crt
export SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt
export CAIDO_API_TOKEN=${TOKEN}

# Add CA to browser trust store
if command -v certutil >/dev/null 2>&1; then
  mkdir -p "${RUNTIME_HOME}/.pki/nssdb"
  certutil -N -d "sql:${RUNTIME_HOME}/.pki/nssdb" --empty-password 2>/dev/null || true
  certutil -A -n "Testing Root CA" -t "C,," -i /app/certs/ca.crt -d "sql:${RUNTIME_HOME}/.pki/nssdb" 2>/dev/null || true
else
  echo "INFO: certutil is unavailable; browser trust-store bootstrap skipped." >&2
fi

echo "✅ DuckOps MCP Server ready (Caido proxy on :${CAIDO_PORT})" >&2

# Execute the Go MCP stdio server
trap - EXIT INT TERM
exec /usr/local/bin/duckops-server "$@"
