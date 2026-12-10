#!/usr/bin/env bash
set -euo pipefail

TAG="${1:?usage: deploy.sh <image-tag>}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-${SCRIPT_DIR}/docker-compose.yml}"
ENV_FILE="${ENV_FILE:-${SCRIPT_DIR}/.env}"

if [ -f "$ENV_FILE" ]; then
  set -a
  # shellcheck disable=SC1090
  . "$ENV_FILE"
  set +a
fi

OWNER="${REGISTRY_OWNER:-bsukiennik}"
BACKEND="ghcr.io/${OWNER}/area-backend"
FRONTEND="ghcr.io/${OWNER}/area-frontend"
VERSION_URL="${VERSION_URL:-http://127.0.0.1:8080/version}"
FRONTEND_URL="${FRONTEND_URL:-http://127.0.0.1:5173/}"
STATE_FILE="${STATE_FILE:-${SCRIPT_DIR}/.release}"
PREVIOUS_FILE="${PREVIOUS_FILE:-${SCRIPT_DIR}/.previous-release}"

compose() {
  local tag="$1"
  shift
  IMAGE_TAG="$tag" docker compose -f "$COMPOSE_FILE" "$@"
}

deploy_tag() {
  local tag="$1"
  compose "$tag" pull || return 1
  compose "$tag" up -d || return 1
}

image_metadata() {
  docker image inspect "$BACKEND:$1" \
    --format '{{index .Config.Labels "org.opencontainers.image.version"}}|{{index .Config.Labels "org.opencontainers.image.revision"}}'
}

check_release() {
  local tag="$1" metadata expected_version expected_commit body attempt
  if ! metadata="$(image_metadata "$tag")"; then
    echo "Cannot inspect $BACKEND:$tag" >&2
    return 1
  fi
  expected_version="${metadata%%|*}"
  expected_commit="${metadata##*|}"
  if [ -z "$expected_version" ] || [ -z "$expected_commit" ]; then
    echo "Missing version/revision labels on $BACKEND:$tag" >&2
    return 1
  fi

  body=""
  for attempt in $(seq 1 30); do
    if body="$(curl -fsS "$VERSION_URL" 2>/dev/null)"; then
      break
    fi
    sleep 2
  done
  if [ -z "$body" ]; then
    echo "Version endpoint $VERSION_URL did not answer for $tag" >&2
    return 1
  fi
  if ! printf '%s' "$body" | jq -e \
      --arg version "$expected_version" --arg commit "$expected_commit" \
      '.version == $version and .commit == $commit' >/dev/null; then
    echo "Running product reports $body, expected version=$expected_version commit=$expected_commit" >&2
    return 1
  fi
  if ! curl -fsS -o /dev/null "$FRONTEND_URL"; then
    echo "Frontend $FRONTEND_URL did not answer for $tag" >&2
    return 1
  fi
  echo "Post-deployment check passed for $tag (version=$expected_version commit=${expected_commit::7})"
}

current=""
if [ -f "$STATE_FILE" ]; then
  current="$(tr -d '\n' < "$STATE_FILE")"
fi

echo "Deploying $BACKEND:$TAG and $FRONTEND:$TAG"
echo "Currently deployed: ${current:-none}"

if deploy_tag "$TAG" && check_release "$TAG"; then
  if [ -n "$current" ] && [ "$current" != "$TAG" ]; then
    printf '%s\n' "$current" > "$PREVIOUS_FILE"
  fi
  printf '%s\n' "$TAG" > "$STATE_FILE"
  echo "Release $TAG is live and recorded."
  exit 0
fi

echo "Post-deployment check FAILED for $TAG; rollout stopped." >&2
if [ -n "$current" ] && [ "$current" != "$TAG" ]; then
  echo "Automatically rolling back to $current" >&2
  if deploy_tag "$current" && check_release "$current"; then
    printf '%s\n' "$current" > "$STATE_FILE"
    echo "Automatic rollback to $current succeeded." >&2
  else
    echo "Automatic rollback to $current also failed; manual intervention required." >&2
  fi
else
  echo "No previous release recorded, nothing to roll back to." >&2
fi
exit 1
