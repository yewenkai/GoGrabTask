#!/bin/sh
set -eu

base_url="${BASE_URL:-http://localhost:8080}"
username="${ADMIN_USERNAME:-admin}"
password="${ADMIN_PASSWORD:-admin123}"
cookie_file="$(mktemp)"
trap 'rm -f "$cookie_file"' EXIT

curl --fail --silent --show-error "$base_url/healthz" >/dev/null
curl --fail --silent --show-error "$base_url/readyz" >/dev/null
curl --fail --silent --show-error \
  -H 'Content-Type: application/json' \
  -c "$cookie_file" \
  -d "{\"username\":\"$username\",\"password\":\"$password\"}" \
  "$base_url/api/v1/auth/login" >/dev/null
curl --fail --silent --show-error \
  -b "$cookie_file" \
  "$base_url/api/v1/auth/me" >/dev/null
curl --fail --silent --show-error \
  -b "$cookie_file" \
  "$base_url/api/v1/tasks?page_size=5" >/dev/null

echo "GoGrabTask smoke test passed: $base_url"
