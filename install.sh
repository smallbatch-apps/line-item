#!/bin/sh
# Installs the line-item CLI (used for `line-item login`, `status` and
# `assign`) from the latest GitHub release into ~/.local/bin, or
# $LINE_ITEM_INSTALL_DIR.
#
#   curl -fsSL https://raw.githubusercontent.com/smallbatch-apps/line-item/main/install.sh | sh
set -eu

repo="smallbatch-apps/line-item"
dir="${LINE_ITEM_INSTALL_DIR:-$HOME/.local/bin}"

case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) echo "line-item doesn't support $(uname -s) yet." >&2; exit 1 ;;
esac
case "$(uname -m)" in
  arm64 | aarch64) arch=arm64 ;;
  x86_64 | amd64) arch=amd64 ;;
  *) echo "line-item doesn't support $(uname -m) yet." >&2; exit 1 ;;
esac

name="line-item-$os-$arch"
base="https://github.com/$repo/releases/latest/download"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "Downloading ${name}…"
curl -fsSL -o "$tmp/$name" "$base/$name"
curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt"

expected=$(awk -v n="$name" '$2 == n { print $1 }' "$tmp/checksums.txt")
if command -v sha256sum >/dev/null 2>&1; then
  actual=$(sha256sum "$tmp/$name" | cut -d ' ' -f 1)
else
  actual=$(shasum -a 256 "$tmp/$name" | cut -d ' ' -f 1)
fi
if [ -z "$expected" ] || [ "$actual" != "$expected" ]; then
  echo "Checksum mismatch for $name; not installing." >&2
  exit 1
fi

mkdir -p "$dir"
chmod +x "$tmp/$name"
mv -f "$tmp/$name" "$dir/line-item"
echo "Installed $("$dir/line-item" version) to $dir/line-item"

case ":$PATH:" in
  *":$dir:"*) ;;
  *) echo "Note: $dir isn't on your PATH. Add it to your shell profile to run line-item directly." ;;
esac
echo "Next: run \`line-item login\` to sign in."
