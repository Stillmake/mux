#!/bin/bash
# Build, sign, notarize, and publish a release of mux.
# Usage: ./scripts/release.sh [vMAJOR.MINOR.PATCH]
# If no tag is provided, increments patch from latest tag (or defaults to v0.1.0).
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/.." && pwd)
TAP_DIR=${TAP_DIR:-"$ROOT/../homebrew-tap"}
RELEASE_REPO=stillmake/mux
ASC_PROFILE=${ASC_PROFILE:-sm}
export ASC_PROFILE
cd "$ROOT"

for cmd in go git gh asc jq codesign security ditto shasum tar; do
  command -v "$cmd" >/dev/null || { echo "Missing command: $cmd" >&2; exit 1; }
done
gh auth status >/dev/null
test -d "$TAP_DIR/.git" || { echo "Tap checkout not found: $TAP_DIR" >&2; exit 1; }
test -z "$(git status --porcelain)" || { echo 'Source checkout must be clean; commit your changes first.' >&2; exit 1; }
test -z "$(git -C "$TAP_DIR" status --porcelain)" || { echo 'Tap checkout must be clean.' >&2; exit 1; }
git fetch --tags origin
git -C "$TAP_DIR" fetch origin main
test "$(git -C "$TAP_DIR" branch --show-current)" = main || { echo 'Tap must be on main.' >&2; exit 1; }
test "$(git -C "$TAP_DIR" rev-parse HEAD)" = "$(git -C "$TAP_DIR" rev-parse origin/main)" || { echo 'Tap must be up to date with origin/main.' >&2; exit 1; }

if [ "${1:-}" != "" ]; then
  TAG="$1"
  [[ "$TAG" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]] || { echo "Invalid tag '$TAG' (expected vMAJOR.MINOR.PATCH)." >&2; exit 1; }
  VERSION="${BASH_REMATCH[1]}.${BASH_REMATCH[2]}.${BASH_REMATCH[3]}"
else
  LATEST=$(git tag -l 'v[0-9]*' | awk '/^v[0-9]+\.[0-9]+\.[0-9]+$/ { print substr($0, 2) }' | sort -t. -k1,1n -k2,2n -k3,3n | tail -1)
  if [ -z "$LATEST" ]; then
    VERSION="0.1.0"
    TAG="v0.1.0"
  else
    LATEST="v$LATEST"
    [[ "$LATEST" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]] || { echo 'No valid vMAJOR.MINOR.PATCH tag found.' >&2; exit 1; }
    VERSION="${BASH_REMATCH[1]}.${BASH_REMATCH[2]}.$((10#${BASH_REMATCH[3]} + 1))"
    TAG="v$VERSION"
  fi
fi

RELEASE_TAG="$TAG"
if git rev-parse -q --verify "refs/tags/$TAG" >/dev/null; then
  echo "Tag $TAG already exists." >&2; exit 1
fi
if gh release view "$RELEASE_TAG" --repo "$RELEASE_REPO" >/dev/null 2>&1; then
  echo "Release $RELEASE_TAG already exists." >&2; exit 1
fi

if [ -z "${SIGNING_IDENTITY:-}" ]; then
  IDENTITIES=$(security find-identity -v -p codesigning | sed -n 's/.*"\(Developer ID Application: [^"]*\)".*/\1/p')
  [ "$(printf '%s\n' "$IDENTITIES" | grep -c 'Developer ID Application:' || true)" -eq 1 ] || { echo 'Set SIGNING_IDENTITY to your Developer ID Application certificate.' >&2; exit 1; }
  SIGNING_IDENTITY=$IDENTITIES
fi
AUTH_STATUS=$(asc auth status --output json)
STORED_IN=$(printf '%s' "$AUTH_STATUS" | jq -er --arg p "$ASC_PROFILE" '.credentials[] | select(.name == $p) | .storedIn') || { echo "Missing asc profile: $ASC_PROFILE" >&2; exit 1; }
if [ "$STORED_IN" != keychain ]; then export ASC_BYPASS_KEYCHAIN=1; fi

go test -race ./...

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
mkdir -p "$WORK/dist"
for target in darwin/arm64 darwin/amd64 linux/arm64 linux/amd64; do
  os=${target%/*}; arch=${target#*/}
  name="mux_${VERSION}_${os}_${arch}"
  mkdir -p "$WORK/$name"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags="-s -w -X main.version=$TAG" -o "$WORK/$name/mux" ./cmd/mux
  cp README.md LICENSE "$WORK/$name/"
  if [ "$os" = darwin ]; then
    codesign --force --sign "$SIGNING_IDENTITY" --options runtime --timestamp "$WORK/$name/mux"
    codesign --verify --strict --verbose=2 "$WORK/$name/mux"
  fi
done

# Submit both signed macOS binaries together; keep the distribution archives separate.
mkdir -p "$WORK/notary/arm64" "$WORK/notary/amd64"
cp "$WORK/mux_${VERSION}_darwin_arm64/mux" "$WORK/notary/arm64/mux"
cp "$WORK/mux_${VERSION}_darwin_amd64/mux" "$WORK/notary/amd64/mux"
ditto -c -k --keepParent "$WORK/notary" "$WORK/notary.zip"
asc notarization submit --file "$WORK/notary.zip" --wait

for target in darwin/arm64 darwin/amd64 linux/arm64 linux/amd64; do
  os=${target%/*}; arch=${target#*/}
  name="mux_${VERSION}_${os}_${arch}"
  COPYFILE_DISABLE=1 tar -C "$WORK/$name" -czf "$WORK/dist/$name.tar.gz" .
done
(cd "$WORK/dist" && shasum -a 256 *.tar.gz > checksums.txt)
ARM_SHA=$(shasum -a 256 "$WORK/dist/mux_${VERSION}_darwin_arm64.tar.gz" | awk '{print $1}')
INTEL_SHA=$(shasum -a 256 "$WORK/dist/mux_${VERSION}_darwin_amd64.tar.gz" | awk '{print $1}')
LINUX_ARM_SHA=$(shasum -a 256 "$WORK/dist/mux_${VERSION}_linux_arm64.tar.gz" | awk '{print $1}')
LINUX_INTEL_SHA=$(shasum -a 256 "$WORK/dist/mux_${VERSION}_linux_amd64.tar.gz" | awk '{print $1}')

mkdir -p "$TAP_DIR/Formula"
cat > "$WORK/mux.rb" <<FORMULA
class Mux < Formula
  desc "TUI tool for browsing and managing tmux sessions"
  homepage "https://github.com/stillmake/mux"
  license "MIT"
  depends_on "tmux"
  version "$VERSION"

  on_macos do
    on_arm do
      url "https://github.com/stillmake/mux/releases/download/v#{version}/mux_#{version}_darwin_arm64.tar.gz"
      sha256 "$ARM_SHA"
    end
    on_intel do
      url "https://github.com/stillmake/mux/releases/download/v#{version}/mux_#{version}_darwin_amd64.tar.gz"
      sha256 "$INTEL_SHA"
    end
  end
  on_linux do
    on_arm do
      url "https://github.com/stillmake/mux/releases/download/v#{version}/mux_#{version}_linux_arm64.tar.gz"
      sha256 "$LINUX_ARM_SHA"
    end
    on_intel do
      url "https://github.com/stillmake/mux/releases/download/v#{version}/mux_#{version}_linux_amd64.tar.gz"
      sha256 "$LINUX_INTEL_SHA"
    end
  end

  def install
    bin.install "mux"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/mux --version")
  end
end
FORMULA

echo "Publishing $TAG from $(git rev-parse --short HEAD) to $RELEASE_REPO"
git tag "$TAG"
git push origin "$TAG"
if [ -f "$ROOT/release-notes/$TAG.md" ]; then
  cat "$ROOT/release-notes/$TAG.md" > "$WORK/notes.md"
  printf '\nSource commit: %s\n' "$(git rev-parse HEAD)" >> "$WORK/notes.md"
else
  printf 'Source commit: %s\n' "$(git rev-parse HEAD)" > "$WORK/notes.md"
fi
gh release create "$RELEASE_TAG" "$WORK"/dist/* --repo "$RELEASE_REPO" --verify-tag --title "mux $VERSION" --notes-file "$WORK/notes.md"
cp "$WORK/mux.rb" "$TAP_DIR/Formula/mux.rb"
git -C "$TAP_DIR" add Formula/mux.rb
git -C "$TAP_DIR" commit -m "mux: $VERSION"
git -C "$TAP_DIR" push origin main
echo "Released $TAG. Install with: brew install stillmake/tap/mux"
