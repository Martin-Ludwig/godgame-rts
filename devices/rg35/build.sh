#!/usr/bin/env bash
# Builds the port for the Anbernic RG 35 (aarch64, glibc 2.36) inside an arm64 container.
# The result in dist/rg35 is copied as it is into /roms/ports on the SD card:
#   Godgame.sh        the entry in the menu "Ports"
#   godgame/godgame   the game
#
# Env:
#   ENGINE  container runtime (default: podman, or docker if there is no podman)
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
ENGINE="${ENGINE:-$(command -v podman >/dev/null && echo podman || echo docker)}"
IMAGE="godgame-rg35"
OUT="dist/rg35"
TAGS="sdl es2 rg35"

# The same Go version as on this computer, e.g. "go1.27.4 X:..." -> "1.27.4"
GO_VERSION="$(cd "$ROOT" && go env GOVERSION | sed 's/^go//; s/[ -].*//')"

if [ -z "${SKIP_IMAGE:-}" ]; then
  echo ">> Image $IMAGE (Go $GO_VERSION)"
  "$ENGINE" build --platform linux/arm64 --build-arg GO_VERSION="$GO_VERSION" -t "$IMAGE" "$SCRIPT_DIR"
fi

echo ">> Building $OUT"
rm -rf "${ROOT:?}/$OUT"
mkdir -p "$ROOT/$OUT/godgame"
# The check runs in the container too, so this computer needs no tools for arm64.
"$ENGINE" run --rm --platform linux/arm64 \
  -v "$ROOT":/src -w /src \
  -v godgame-gocache:/root/.cache/go-build \
  -v godgame-gomod:/root/go/pkg/mod \
  "$IMAGE" bash -euo pipefail -c "
    go build -buildvcs=false -trimpath -ldflags='-s -w' -tags '$TAGS' -o $OUT/godgame/godgame .
    readelf -d $OUT/godgame/godgame | grep NEEDED
    newest=\$(objdump -T $OUT/godgame/godgame | grep -o 'GLIBC_[0-9.]*' | sort -uV | tail -1)
    echo \"newest glibc symbol: \$newest\"
    [ \"\$(printf '%s\n' \"\$newest\" GLIBC_2.36 | sort -V | tail -1)\" = GLIBC_2.36 ]"

cp "$SCRIPT_DIR/Godgame.sh" "$ROOT/$OUT/"
chmod +x "$ROOT/$OUT/Godgame.sh"
echo "built $(cat "$ROOT/core/VERSION") -> $OUT"
