# Derive the domestic customer version for packaging.
# Prints three lines: VER, SHORT, FILEVER.
# RELAY_VERSION wins, then GITHUB_REF_NAME=relay-v*, then an exact git tag.
# An untagged tree falls back to v0.1.30-relay.
set -eu

raw="${RELAY_VERSION:-}"
if [ -z "$raw" ] && [ -n "${GITHUB_REF_NAME:-}" ]; then
  case "$GITHUB_REF_NAME" in
    relay-v*) raw="$GITHUB_REF_NAME" ;;
  esac
fi
if [ -z "$raw" ]; then
  raw=$(git describe --tags --exact-match --match 'relay-v*' 2>/dev/null || true)
fi
if [ -z "$raw" ]; then
  echo "relay-version: no RELAY_VERSION or relay-v* tag; using v0.1.30-relay" >&2
  raw="v0.1.30-relay"
fi

# Accept relay-v0.1.31, v0.1.31-relay, v0.1.31, or 0.1.31d.
plain=$(printf '%s' "$raw" | sed -e 's/^relay-//' -e 's/^v//' -e 's/^V//' -e 's/-relay$//')
case "$plain" in
  [0-9]*.[0-9]*.[0-9]*) ;;
  *)
    echo "relay-version: $raw is not a version" >&2
    exit 1
    ;;
esac

# Windows FILEVERSION is four numbers. A letter revision stays in SHORT.
nums=$(printf '%s' "$plain" | sed 's/^\([0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*\).*/\1/')
VER="v${plain}-relay"
SHORT="$plain"
FILEVER="${nums}.0"
printf '%s\n%s\n%s\n' "$VER" "$SHORT" "$FILEVER"
